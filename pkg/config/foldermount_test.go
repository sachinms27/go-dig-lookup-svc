package config

import (
	"errors"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestGetFilesinFolder(t *testing.T) {
	fetcher := &filesystemOperationFetcher{}
	_, err := fetcher.getFileInFolder(".")
	assert.Nil(t, err)

	_, err1 := fetcher.getFileInFolder("junk")
	assert.NotNil(t, err1)

}

type mockfilestat struct {
	isDir bool
	name  string
}

func (fs *mockfilestat) ModTime() time.Time {
	panic("implement me")
}

func (fs *mockfilestat) Name() string {
	return fs.name
}
func (fs *mockfilestat) Size() int64 {
	panic("implement me")
}
func (fs *mockfilestat) Mode() os.FileMode {
	panic("implement me")
}
func (fs *mockfilestat) IsDir() bool {
	return fs.isDir
}
func (fs *mockfilestat) Sys() interface{} { return nil }
func TestGetSecretFromFileList(t *testing.T) {
	fetcher := &filesystemOperationFetcher{}
	mockfilestat1 := &mockfilestat{isDir: false, name: "foldermount_test.go"}
	fileList := []os.FileInfo{}
	fileList = append(fileList, mockfilestat1)
	secretMap, err := fetcher.getSecretFromFileList(fileList, ".")
	assert.Nil(t, err)
	assert.NotNil(t, secretMap)
	assert.True(t, len(secretMap) > 0)

	mockfilestat1 = &mockfilestat{isDir: false, name: "junk.go"}
	fileList = []os.FileInfo{}
	fileList = append(fileList, mockfilestat1)
	_, err = fetcher.getSecretFromFileList(fileList, ".")
	assert.NotNil(t, err)
}

type filesystemOperationFetcher1 struct {
	errorGetFileInFolder       bool
	errorGetSecretFromFileList bool
	fileInfoList               []os.FileInfo
	secretMap                  map[string]string
}

func (fc *filesystemOperationFetcher1) getFileInFolder(folder string) ([]os.FileInfo, error) {
	var err error = nil
	if fc.errorGetFileInFolder {
		err = errors.New("")
	}
	return fc.fileInfoList, err
}

func (fc *filesystemOperationFetcher1) getSecretFromFileList(fileList []os.FileInfo, folder string) (map[string]string, error) {
	var err error = nil
	if fc.errorGetSecretFromFileList {
		err = errors.New("")
	}
	return fc.secretMap, err
}
func TestLoadFromFolder(t *testing.T) {
	fc := &folderConfig{rootFolder: ".", refreshTimeIntervalSecs: time.Duration(100) * time.Second}
	fetcher := &filesystemOperationFetcher1{errorGetFileInFolder: true, errorGetSecretFromFileList: true}
	err := fc.loadFromFolder(fetcher)
	assert.NotNil(t, err)

	fetcher = &filesystemOperationFetcher1{errorGetFileInFolder: false, errorGetSecretFromFileList: true}
	err = fc.loadFromFolder(fetcher)
	assert.NotNil(t, err)

	secretMap := make(map[string]string)
	secretMap["key1"] = "val"
	fetcher = &filesystemOperationFetcher1{errorGetFileInFolder: false, errorGetSecretFromFileList: false, secretMap: secretMap}
	err = fc.loadFromFolder(fetcher)
	assert.Nil(t, err)
	val, ok := fc.Secret("key1")
	assert.True(t, ok)
	assert.Equal(t, val, secretMap["key1"])

	val, _ = fc.Setting("key1", "value1")
	assert.Equal(t, val, "value1")

	val2, _ := fc.Value("key1", "value1")
	assert.Equal(t, val2, "value1")
}

func TestInitialize(t *testing.T) {
	fc := &folderConfig{rootFolder: ".", refreshTimeIntervalSecs: time.Duration(1) * time.Second}
	fetcher := &filesystemOperationFetcher1{errorGetFileInFolder: true, errorGetSecretFromFileList: true}
	_, err := initialize(fc, fetcher)
	assert.NotNil(t, err)

	secretMap := make(map[string]string)
	secretMap["key1"] = "val"
	fetcher = &filesystemOperationFetcher1{errorGetFileInFolder: false, errorGetSecretFromFileList: false, secretMap: secretMap}
	stop, err1 := initialize(fc, fetcher)
	time.Sleep(time.Duration(1) * time.Second)
	assert.Nil(t, err1)
	assert.NotNil(t, stop)
}
func TestInvalidFolderMountSource(t *testing.T) {
	os.Setenv("SYS_SECRET_PATH", "")
	defer os.Unsetenv("SYS_SECRET_PATH")
	ec := envConfig{}
	cfg, err := FromFolderMount(&ec)
	assert.NotNil(t, err)
	assert.Nil(t, cfg)
}
