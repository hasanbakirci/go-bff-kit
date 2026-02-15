package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	App      Appdx    `mapstructure:"app"`
	Server   Server   `mapstructure:"server"`
	Client   Client   `mapstructure:"client"`
	Services Services `mapstructure:"services"`
}

type Appdx struct {
	Env  string `mapstructure:"env"`
	Port string `mapstructure:"port"`
}

type Server struct {
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
}

type Client struct {
	Timeout          time.Duration `mapstructure:"timeout"`
	RetryCount       int           `mapstructure:"retry_count"`
	CircuitBreakerCB float64       `mapstructure:"circuit_breaker_ratio"`
}

type Services struct {
	Product ProductService `mapstructure:"product"`
	User    UserService    `mapstructure:"user"`
}

type ProductService struct {
	URL string `mapstructure:"url"`
}

type UserService struct {
	URL string `mapstructure:"url"`
}

func Load(env string) (*Config, error) {
	v := viper.New()

	// 1. Load Environment Variables (Highest Priority overrides)
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// 2. Determine Environment
	// Priority: 1. Argument, 2. APP_ENV, 3. Default "dev"
	if env == "" {
		env = os.Getenv("APP_ENV")
	}
	if env == "" {
		env = "dev"
	}

	// 3. Load Config File (config.{env}.yaml)
	v.SetConfigName(fmt.Sprintf("config.%s", env))
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./configs")

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file for env '%s': %w", env, err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unable to decode into struct: %w", err)
	}

	// Set Env in struct for reference
	cfg.App.Env = env

	return &cfg, nil
}
