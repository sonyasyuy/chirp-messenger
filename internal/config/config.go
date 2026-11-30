package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	LogLevel string `yaml:"logLevel"`
}

func NewConfig(path string) (*Config, error) {
	cfg := &Config{}
	if err := ParseYamlTOConfig(path, cfg); err != nil {
		return &Config{}, fmt.Errorf("failed to load config %w", err)
	}
	return cfg, nil
}

func ParseYamlTOConfig(path string, object any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read config file: %w", err)
	}

	if err := yaml.Unmarshal(data, object); err != nil {
		return fmt.Errorf("unmarshal config: %w", err)
	}
	return nil
}
