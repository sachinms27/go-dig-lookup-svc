package config

import (
	"context"
	"errors"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Azure/azure-sdk-for-go/services/keyvault/2016-10-01/keyvault"
	"github.com/stretchr/testify/assert"
)

type mockKeyVaultClient struct {
}

type mockKeyVaultClient2 struct {
}

type mockKeyVaultClientWithNil struct {
}

type mockKeyVaultClientWithNil2 struct {
}

type mockSecretsIterator struct {
}

var isdone uint32

func (si *mockSecretsIterator) NotDone() bool {
	return atomic.SwapUint32(&isdone, 1) == 0
}

func (si *mockSecretsIterator) Values() []keyvault.SecretItem {
	secrets := make([]keyvault.SecretItem, 2)
	id := "vault/SYS-SECRET"
	secrets[0] = keyvault.SecretItem{ID: &id}
	id2 := "SECRET"
	secrets[1] = keyvault.SecretItem{ID: &id2}
	return secrets
}

func (si *mockSecretsIterator) NextWithContext(ctx context.Context) (err error) {
	return nil
}

func (mkv *mockKeyVaultClient) getSecret(ctx context.Context, secretName string) (keyvault.SecretBundle, error) {
	mp := make(map[string]keyvault.SecretBundle)
	id := "vault/SYS-SECRET"
	v := "testvalue"
	mp["SYS-SECRET"] = keyvault.SecretBundle{Value: &v, ID: &id}
	id2 := "SECRET"
	v2 := "testvalue"
	mp["SECRET"] = keyvault.SecretBundle{Value: &v2, ID: &id2}

	return mp[secretName], nil
}

func (mkv *mockKeyVaultClient) getSecrets(ctx context.Context) (secretsIterator, error) {
	return &mockSecretsIterator{}, nil
}

func (mkv *mockKeyVaultClient2) getSecret(ctx context.Context, secretName string) (keyvault.SecretBundle, error) {
	mp := make(map[string]keyvault.SecretBundle)
	id := "vault/SYS-SECRET"
	v := "newvalue"
	mp["SYS-SECRET"] = keyvault.SecretBundle{Value: &v, ID: &id}
	id2 := "SECRET"
	v2 := "testvalue"
	mp["SECRET"] = keyvault.SecretBundle{Value: &v2, ID: &id2}

	return mp[secretName], nil
}

func (mkv *mockKeyVaultClient2) getSecrets(ctx context.Context) (secretsIterator, error) {
	return &mockSecretsIterator{}, nil
}

func (mkv *mockKeyVaultClientWithNil) getSecret(ctx context.Context, secretName string) (keyvault.SecretBundle, error) {
	return keyvault.SecretBundle{}, errors.New("error")
}

func (mkv *mockKeyVaultClientWithNil) getSecrets(ctx context.Context) (secretsIterator, error) {
	return &mockSecretsIterator{}, errors.New("error")
}

func (mkv *mockKeyVaultClientWithNil2) getSecret(ctx context.Context, secretName string) (keyvault.SecretBundle, error) {
	return keyvault.SecretBundle{}, errors.New("error")
}

func (mkv *mockKeyVaultClientWithNil2) getSecrets(ctx context.Context) (secretsIterator, error) {
	return &mockSecretsIterator{}, nil
}

func TestAKVSetting(t *testing.T) {
	cfg := azureKeyVault{}

	val, ok := cfg.Setting("secret", "foo")
	assert.Equal(t, val, "foo")
	assert.False(t, ok)
}

func TestAKVValue(t *testing.T) {
	cfg := azureKeyVault{}

	val, ok := cfg.Value("secret", "foo")
	assert.Equal(t, val, "foo")
	assert.False(t, ok)
}

func TestAKVSecret(t *testing.T) {
	cfg := azureKeyVault{refreshTimeIntervalSecs: 1000}

	ch, _ := cfg.Initialize(context.Background(), &mockKeyVaultClient{})
	val, ok := cfg.Secret("sys.secret")
	assert.Equal(t, val, "testvalue")
	assert.True(t, ok)
	close(ch)

	atomic.StoreUint32(&isdone, 0)
}

func TestSecretFromChainConfig(t *testing.T) {
	sources := make([]Configuration, 0, 10)

	sources = append(sources, &envConfig{})

	os.Setenv("A_REAL_CONFIG_SETTING", "foo")
	defer os.Unsetenv("A_REAL_CONFIG_SETTING")

	cfg := azureKeyVault{refreshTimeIntervalSecs: 1}

	ch, err := cfg.Initialize(context.Background(), &mockKeyVaultClient{})
	assert.Nil(t, err)

	sources = append(sources, &cfg)
	chainCfg := (chainConfig)(sources)

	val, ok := chainCfg.Secret("sys.secret")
	assert.Equal(t, val, "testvalue")
	assert.True(t, ok)

	atomic.StoreUint32(&isdone, 0)
	err = cfg.loadFromAkv(context.Background(), &mockKeyVaultClient2{})
	assert.Nil(t, err)

	val, ok = chainCfg.Secret("sys.secret")
	assert.Equal(t, val, "newvalue")
	assert.True(t, ok)

	atomic.StoreUint32(&isdone, 0)
	err = cfg.loadFromAkv(context.Background(), &mockKeyVaultClient2{})
	assert.Nil(t, err)

	val, ok = chainCfg.Secret("secret")
	assert.Equal(t, val, "testvalue")
	assert.True(t, ok)
	time.Sleep(time.Millisecond * 1200)
	close(ch)
}

func TestAzureKeyClient(t *testing.T) {
	cl, _ := getAzureKeyClient()
	assert.NotNil(t, cl)
}

func TestAzureKeyClientGetSecretsIsNil(t *testing.T) {
	cfg := azureKeyVault{refreshTimeIntervalSecs: 1000}
	_, err := cfg.Initialize(context.Background(), &mockKeyVaultClientWithNil{})
	assert.NotNil(t, err)
	atomic.StoreUint32(&isdone, 0)
}

func TestAzureKeyClientGetSecretIsNil(t *testing.T) {
	cfg := azureKeyVault{refreshTimeIntervalSecs: 1000}
	_, err := cfg.Initialize(context.Background(), &mockKeyVaultClientWithNil2{})
	assert.Nil(t, err)
	atomic.StoreUint32(&isdone, 0)
}

func TestInvalidAzureEnvironment(t *testing.T) {
	os.Setenv("AZURE_ENVIRONMENT", "ABC")
	defer os.Unsetenv("AZURE_ENVIRONMENT")
	_, err := getAzureKeyClient()
	assert.NotNil(t, err)
}

func TestValidateKeyVaultURL(t *testing.T) {
	cfg, err := getAzureKeyVaultConfig("invalid", 2)
	assert.NotNil(t, err)
	assert.Nil(t, cfg)
}

func TestInvalidKeyvaultSource(t *testing.T) {
	os.Setenv("SYS_KEYVAULT_SOURCE", "abc")
	os.Setenv("SYS_KEYVAULT_URL", "http://test.com")
	os.Setenv("SYS_KEYVAULT_REFRESH_INTERVAL_SECS", "2")
	defer os.Unsetenv("SYS_KEYVAULT_SOURCE")
	defer os.Unsetenv("SYS_KEYVAULT_URL")
	defer os.Unsetenv("SYS_KEYVAULT_REFRESH_INTERVAL_SECS")
	ec := envConfig{}
	cfg, err := FromKeyVault(&ec)
	assert.NotNil(t, err)
	assert.Nil(t, cfg)
}

func TestAzureFetcher(t *testing.T) {
	a := azureSecretsFetcher{}
	sb, err := a.getSecret(context.Background(), "abc")
	assert.NotNil(t, err)
	assert.Nil(t, sb.ID)
}

func TestAzureFetcherSecrets(t *testing.T) {
	a := azureSecretsFetcher{}
	_, err := a.getSecrets(context.Background())
	assert.NotNil(t, err)
}
