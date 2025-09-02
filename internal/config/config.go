package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	Db_url  string `json:"db_url"`
	Current_user_name string `json:"current_user_name"`
}

const configFileName = "/.gatorconfig.json"

func Read() Config {
	path, err := GetConfigPath()
	if err != nil {
		panic(err)
	}

	data, err := os.ReadFile(path) 
	if err != nil {
		panic(err)
	}

	var config Config
	json.Unmarshal(data, &config)

	return config
}

func (c Config) SetUser(username string) error {
	c.Current_user_name = username

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	path, err := GetConfigPath()
	if err != nil {
		return err
	}

	err = os.WriteFile(path, data, 0644)
	if err != nil {
		return err
	}
	return nil
}

func GetConfigPath() (string, error) {
	dir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return dir + configFileName, nil
}