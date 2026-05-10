package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DBUrl           string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`
}

func (cfg *Config) SetUser(username string) error {
	cfg.CurrentUserName = username

	return write(*cfg)
}

func Read() *Config {
	configPath, err := getConfigPath()
	if err != nil {
		fmt.Println("error loading config", err)
		return nil
	}
	data, err := os.ReadFile(configPath)
	if err != nil {
		fmt.Println("error reading file", err)
		return nil
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		fmt.Println("error parsing JSON", err)
		return nil
	}

	return &config
}

func write(cfg Config) error {
	configPath, err := getConfigPath()

	if err != nil {
		fmt.Println(err)
		return err
	}

	content, err := json.Marshal(cfg)
	if err != nil {
		fmt.Println("error parsing config", err)
		return err
	}

	err = os.WriteFile(configPath, content, 0644)
	if err != nil {
		fmt.Println("error writing file", err)
		return err
	}

	return nil
}

func getConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("error reading home dir")
		return "", err
	}

	configPath := filepath.Join(homeDir, configFileName)
	return configPath, nil
}
