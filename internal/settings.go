package UploadToMealie

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type settings struct {
	Email   string
	Passwd  string
	BaseUrl string
	Urls    []string
}

func (s *settings) IsInitialized() bool {
	return s.BaseUrl != "" && s.Email != "" && s.Passwd != ""
}

const configFileName = ".uploadtomealiecfg"

func readConfig() (*settings, error) {
	cfgFile := getConfigFile()
	data, err := os.ReadFile(cfgFile)
	if err != nil {
		return nil, err
	}

	var cred settings

	err = json.Unmarshal(data, &cred)
	if err != nil {
		return nil, err
	}
	return &cred, nil
}

func writeConfig(cred *settings) {
	cfgFile := getConfigFile()

	data, _ := json.Marshal(cred)

	file, err := os.OpenFile(cfgFile, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0664)
	if err != nil {
		fmt.Println("error opening config:", err)
		return
	}
	defer file.Close()

	_, err = file.Write(data)
	if err != nil {
		fmt.Println("error writing config:", err)
		return
	}
}

func getConfigFile() string {
	path, _ := os.UserHomeDir()
	return filepath.Join(path, configFileName)
}
