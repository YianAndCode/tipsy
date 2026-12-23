package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// NewConfig reads and returns Config from the given yaml file path.
func NewConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cnf Config
	if err := yaml.Unmarshal(data, &cnf); err != nil {
		return nil, err
	}

	return &cnf, nil
}
