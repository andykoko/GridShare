// Package config provides configuration management for GridShare CLI.
package config

import (
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Config holds the CLI configuration.
type Config struct {
	ServerURL string `yaml:"server_url"`
	Token     string `yaml:"token"`
}

// DefaultConfigDir returns the default config directory.
func DefaultConfigDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".gridshare"
	}
	return filepath.Join(home, ".gridshare")
}

// Load loads the configuration from file.
func Load(configPath string) (*Config, error) {
	if configPath == "" {
		configPath = filepath.Join(DefaultConfigDir(), "config.yaml")
	}

	viper.SetConfigFile(configPath)
	viper.SetDefault("server_url", "http://localhost:8080")

	if err := viper.ReadInConfig(); err != nil {
		if !os.IsNotExist(err) {
			return nil, err
		}
	}

	cfg := &Config{
		ServerURL: viper.GetString("server_url"),
		Token:     viper.GetString("token"),
	}

	return cfg, nil
}

// Save saves the configuration to file.
func Save(cfg *Config, configPath string) error {
	if configPath == "" {
		configPath = filepath.Join(DefaultConfigDir(), "config.yaml")
	}

	if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
		return err
	}

	viper.Set("server_url", cfg.ServerURL)
	viper.Set("token", cfg.Token)

	return viper.WriteConfigAs(configPath)
}
