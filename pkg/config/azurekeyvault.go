package config

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/Azure/azure-sdk-for-go/services/keyvault/2016-10-01/keyvault"
	"github.com/Azure/azure-sdk-for-go/services/keyvault/auth"
)

type azureKeyVault struct {
	secrets                 map[string]string
	refreshTimeIntervalSecs time.Duration
	mux                     sync.Mutex
}

type azureSecretsFetcher struct {
	vaultURL  string
	keyClient keyvault.BaseClient
}

type azureKeyVaultClient interface {
	getSecret(ctx context.Context, secretName string) (keyvault.SecretBundle, error)
	getSecrets(ctx context.Context) (secretsIterator, error)
}

type secretsIterator interface {
	NotDone() bool
	Values() []keyvault.SecretItem
	NextWithContext(ctx context.Context) (err error)
}

// Setting gets the value of a setting
func (akv *azureKeyVault) Setting(name string, defaultValue string) (string, bool) {
	return defaultValue, false
}

// Value gets the value of a setting
func (akv *azureKeyVault) Value(name string, defaultValue interface{}) (interface{}, bool) {
	return defaultValue, false
}

// Secret gets the value of a secret
func (akv *azureKeyVault) Secret(name string) (string, bool) {
	secretName := strings.ReplaceAll(strings.ToUpper(name), ".", "-")

	akv.mux.Lock()
	defer akv.mux.Unlock()

	val, ok := akv.secrets[secretName]
	return val, ok
}

func getAzureKeyVaultConfig(vaultURL string, refreshInterval int) (Configuration, error) {
	akv := &azureKeyVault{refreshTimeIntervalSecs: time.Duration(refreshInterval) * time.Second}
	azureKeyClient, err := getAzureKeyClient()
	if err != nil {
		return nil, errors.New("could not get key vault client")
	}

	stopVaultFetch, err = akv.Initialize(context.Background(), azureSecretsFetcher{vaultURL: vaultURL, keyClient: azureKeyClient})
	if err != nil {
		return nil, errors.New("could not initialize key vault")
	}

	return akv, nil
}

func (akv *azureKeyVault) Initialize(context context.Context, keyvaultClient azureKeyVaultClient) (chan bool, error) {
	err := akv.loadFromAkv(context, keyvaultClient)

	if err != nil {
		return nil, err
	}

	stop := make(chan bool, 1)
	go func() {
		ticker := time.NewTicker(akv.refreshTimeIntervalSecs)
		for {
			select {
			case <-ticker.C:
				err = akv.loadFromAkv(context, keyvaultClient)
				if err != nil {
					dbgPrintf("Config: secrets from Azure key vault could not be refreshed: %v\n", err)
				}
			case <-stop:
				return
			}
		}
	}()

	return stop, nil
}

func (akv *azureKeyVault) loadFromAkv(ctx context.Context, keyVaultClient azureKeyVaultClient) error {
	secretsIterator, err := keyVaultClient.getSecrets(ctx)
	if err != nil {
		dbgPrintf("Config: failed to retrieve the Keyvault secret: %v\n", err)
		return err
	}

	secretsMap := make(map[string]string)
	for secretsIterator.NotDone() {
		secrets := secretsIterator.Values()

		for _, secret := range secrets {
			secretName := *secret.ID
			secretName = substringAfter(secretName, "/")
			secretBundle, err := keyVaultClient.getSecret(ctx, secretName)
			if err != nil {
				dbgPrintf("Config: could not retrieve value for %s: %v\n", secretName, err)
			} else {
				secretsMap[secretName] = *secretBundle.Value
				dbgPrintf("Config: retrieved the value for %s\n", secretName)
			}
		}

		err = secretsIterator.NextWithContext(ctx)
		if err != nil {
			dbgPrintf("Config: failed to get next: %v\n", err)
		}
	}

	akv.mux.Lock()
	defer akv.mux.Unlock()
	akv.secrets = secretsMap

	return nil
}

func getAzureKeyClient() (keyvault.BaseClient, error) {
	keyClient := keyvault.New()
	authorizer, err := auth.NewAuthorizerFromEnvironment()

	if err != nil {
		return keyvault.BaseClient{}, err
	}
	keyClient.Authorizer = authorizer
	return keyClient, nil
}

func (a azureSecretsFetcher) getSecrets(ctx context.Context) (secretsIterator, error) {
	results, err := a.keyClient.GetSecrets(context.Background(), a.vaultURL, nil)
	return &results, err
}

func (a azureSecretsFetcher) getSecret(ctx context.Context, secretName string) (keyvault.SecretBundle, error) {
	return a.keyClient.GetSecret(ctx, a.vaultURL, secretName, "")
}

func substringAfter(value string, a string) string {
	ss := strings.Split(value, a)
	return ss[len(ss)-1]
}
