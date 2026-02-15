package client

import (
	"time"
)

const (
	ProductAPIName = "product-api"
	UserAPIName    = "user-api"
)

type ClientConfig struct {
	Timeout          time.Duration
	RetryCount       int
	CircuitBreakerCB float64
	User             UserConfig
	Product          ProductConfig
}

type UserConfig struct {
	BaseURL string
}

type ProductConfig struct {
	BaseURL string
}

var clientConfigs = map[string]ClientConfig{
	"dev": {
		Timeout:          5 * time.Second,
		RetryCount:       3,
		CircuitBreakerCB: 0.5,
		User: UserConfig{
			BaseURL: "https://jsonplaceholder.typicode.com/users",
		},
		Product: ProductConfig{
			BaseURL: "https://dummyjson.com/products",
		},
	},
	"test": {
		Timeout:          1 * time.Second,
		RetryCount:       1,
		CircuitBreakerCB: 0.1,
		User: UserConfig{
			BaseURL: "http://localhost:8082/users",
		},
		Product: ProductConfig{
			BaseURL: "http://localhost:8083/products",
		},
	},
	"prod": {
		Timeout:          10 * time.Second,
		RetryCount:       5,
		CircuitBreakerCB: 0.7,
		User: UserConfig{
			BaseURL: "https://api.production.com/users",
		},
		Product: ProductConfig{
			BaseURL: "https://api.production.com/products",
		},
	},
}

func GetClientConfig(env string) *ClientConfig {
	if config, ok := clientConfigs[env]; ok {
		return &config
	}
	// Default to dev
	defaultConfig := clientConfigs["dev"]
	return &defaultConfig
}
