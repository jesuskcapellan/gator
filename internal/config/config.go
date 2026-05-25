package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	URL         string `json:"db_url"`
	CurrentUser string `json:"current_user_name"`
}

func Read() Config {
	configPath, err := getConfigFilePath()
	if err != nil {
		fmt.Printf("Error reading config: %s\n", err.Error())
		os.Exit(1)
	}
	file, err := os.Open(configPath)
	if err != nil {
		fmt.Printf("Error reading config: %s\n", err.Error())
		os.Exit(1)
	}
	fileinfo, err := file.Stat()
	if err != nil {
		fmt.Printf("Error reading config: %s\n", err.Error())
		os.Exit(1)
	}
	data := make([]byte, fileinfo.Size())
	_, err = file.Read(data)
	if err != nil {
		fmt.Printf("Error reading config: %s\n", err.Error())
		os.Exit(1)
	}
	config := Config{}
	err = json.Unmarshal(data, &config)
	if err != nil {
		fmt.Printf("Error reading config: %s\n", err.Error())
		os.Exit(1)
	}
	return config
}

func (config *Config) SetUser(username string) error {
	config.CurrentUser = username
	err := write(config)
	if err != nil {
		fmt.Printf("Error setting current user: %s\n", err.Error())
		os.Exit(1)
	}
	return nil
}

func getConfigFilePath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s/.gatorconfig.json", homeDir), nil
}

func write(cfg *Config) error {
	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	configPath, err := getConfigFilePath()
	if err != nil {
		return err
	}
	err = os.WriteFile(configPath, data, 0644)
	if err != nil {
		return err
	}
	return nil
}
