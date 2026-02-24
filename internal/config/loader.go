// Package config contains config stuff
package config

import (
	"encoding/json"
	"log"
	"os"
)

type ConnectionConfig struct {
	Name     string `json:"name"`
	Host     string `json:"host"`
	Port     string `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
}

type Config struct {
	Connections []ConnectionConfig `json:"connections"`
}

func Load() Config {
	data, err := os.ReadFile("internal/config/config.json")
	if err != nil {
		log.Fatalf("Failed to read config.json : %v", err)
		os.Exit(0)
	}

	var config Config
	err = json.Unmarshal(data, &config)
	if err != nil {
		log.Fatalf("Failed to read config.json : %v", err)
	}

	return config
}
