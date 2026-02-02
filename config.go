package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	LibraryPath string `json:"libraryPath"`
}

func GetConfigPath() string {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".easy2kindle")
	_ = os.MkdirAll(dir, 0755)
	return filepath.Join(dir, "config.json")
}

func LoadConfig() Config {
	path := GetConfigPath()
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{} // Return empty config
	}
	var c Config
	json.Unmarshal(data, &c)
	return c
}

func SaveConfig(c Config) error {
	path := GetConfigPath()
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
