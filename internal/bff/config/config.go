package config

import "time"

type BFFConfig struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

var configs = map[string]BFFConfig{
	"dev": {
		Port:         "8080",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	},
	"test": {
		Port:         "8081",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	},
	"prod": {
		Port:         "80",
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	},
}

func GetBFFConfig(env string) *BFFConfig {
	if config, ok := configs[env]; ok {
		return &config
	}
	// Default to dev if environment not found
	defaultConfig := configs["dev"]
	return &defaultConfig
}
