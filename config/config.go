package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Cfg holds the global configuration values.
var Cfg *Config

// Config represents the structure of the configuration file.
type Config struct {
	Server struct {
		Port string `mapstructure:"port"`
	} `mapstructure:"server"`

	RateLimiter struct {
		RPS   float64 `mapstructure:"rps"`   // requests per second
		Burst int     `mapstructure:"burst"` // token bucket burst size
	} `mapstructure:"rate_limiter"`

	Log struct {
		Level  string `mapstructure:"level"`  // debug, info, warn, error
		Format string `mapstructure:"format"` // json or text
	} `mapstructure:"log"`
}

// Load reads configuration from config.yaml and environment variables.
func Load() error {
	v := viper.New()
	v.SetConfigName("config")
	v.AddConfigPath(".")
	v.AddConfigPath("./config")
	v.SetConfigType("yaml")

	// Environment variables override
	v.SetEnvPrefix("APP")
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if err := v.ReadInConfig(); err != nil {
		return fmt.Errorf("error reading config file: %w", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return fmt.Errorf("unable to decode into struct: %w", err)
	}

	// Basic validation
	if cfg.RateLimiter.RPS <= 0 {
		return fmt.Errorf("rate_limiter.rps must be > 0")
	}
	if cfg.RateLimiter.Burst <= 0 {
		return fmt.Errorf("rate_limiter.burst must be > 0")
	}
	if cfg.Server.Port == "" {
		cfg.Server.Port = "8080"
	}
	Cfg = &cfg
	return nil
}