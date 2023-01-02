package config

import (
	"errors"
	"io/ioutil"
	"os"
	"sync/atomic"
	"time"
)

type folderConfig struct {
	rootFolder              string
	refreshTimeIntervalSecs time.Duration
	secret                  atomic.Value
}

type filesystemOperationFetcher struct {
}

type filesystemOperationClient interface {
	getFileInFolder(folder string) ([]os.FileInfo, error)
	getSecretFromFileList(fileList []os.FileInfo, folder string) (map[string]string, error)
}

// FromFolderMount loads configuration from files under a root folder. Each secret is stored as a file under this folder where
// key name is file name
func FromFolderMount(loadedConfigs Configuration) (Configuration, error) {
	folderPath, _ := loadedConfigs.Setting(SettingSecretMountPath, "")
	refreshInterval := GetSettingAsInt(loadedConfigs, SettingSecretMountPathRefreshIntervalSecs, 300)

	if folderPath == "" {
		return nil, errors.New("folder path not found in config")
	}
	fc := &folderConfig{rootFolder: folderPath, refreshTimeIntervalSecs: time.Duration(refreshInterval) * time.Second}
	fetcher := &filesystemOperationFetcher{}
	return initialize(fc, fetcher)

}

func initialize(config *folderConfig, fileOperationClient filesystemOperationClient) (Configuration, error) {
	//ignoring stopping of fetch.
	//in future write to channel to stop it
	_, err := config.loadSecret(fileOperationClient)
	if err != nil {
		return nil, errors.New("could not initialize folder mount")
	}

	return config, nil
}
func (fc *folderConfig) loadSecret(fileOperationClient filesystemOperationClient) (chan bool, error) {
	err := fc.loadFromFolder(fileOperationClient)
	if err != nil {
		return nil, err
	}
	stop := make(chan bool, 1)
	go func() {
		ticker := time.NewTicker(fc.refreshTimeIntervalSecs)
		for {
			select {
			case <-ticker.C:
				err = fc.loadFromFolder(fileOperationClient)
				if err != nil {
					dbgPrintf("Config: secrets from file mount could not be refreshed: %v\n", err)
				}
			case <-stop:
				return
			}
		}
	}()

	return stop, nil
}

// Setting gets the value of a setting
func (fc *folderConfig) Setting(name string, defaultValue string) (string, bool) {
	return defaultValue, false
}

// Value gets the value of a setting
func (fc *folderConfig) Value(name string, defaultValue interface{}) (interface{}, bool) {
	return defaultValue, false
}

// Secret gets the value of a secret
func (fc *folderConfig) Secret(name string) (string, bool) {
	val, ok := fc.secret.Load().(map[string]string)[name]
	return val, ok
}

func (fc *folderConfig) loadFromFolder(fileOperation filesystemOperationClient) error {

	fileList, err := fileOperation.getFileInFolder(fc.rootFolder)
	if err != nil {
		dbgPrintf("No files read from %q: %v\n", fc.rootFolder, err)
		return err
	}

	secretMap, err := fileOperation.getSecretFromFileList(fileList, fc.rootFolder)
	if err != nil {
		dbgPrintf("No secrets read from files %v", err)
		return err
	}
	fc.secret.Store(secretMap)
	return nil
}

func (fc *filesystemOperationFetcher) getFileInFolder(folder string) ([]os.FileInfo, error) {
	fileList, err := ioutil.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	return fileList, nil
}

func (fc *filesystemOperationFetcher) getSecretFromFileList(fileList []os.FileInfo, folder string) (map[string]string, error) {
	secretsMap := make(map[string]string)

	for _, file := range fileList {
		dbgPrintf("reading secret : %q\n", file.Name())
		//reading from file there is a chance that file is opened for write by system that is updating file, in such cases we might read partial secret which can be corrupted.
		//doesn't impact us now as the volume mount is read only currently.
		if !file.IsDir() {
			data, err := ioutil.ReadFile(folder + string(os.PathSeparator) + file.Name())
			if nil != err {
				return nil, err
			}
			secretsMap[file.Name()] = string(data)
		}
	}
	return secretsMap, nil
}
