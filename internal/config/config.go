package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// OrbitConfig holds the entire routing table
type OrbitConfig struct {
	Services map[string]Service `yaml:"services"`
}

// Service represents a single proxy route and its rules
type Service struct {
	Target  string `yaml:"target"`
	CORS    bool   `yaml:"cors"`
	Latency string `yaml:"latency,omitempty"`
	Auth    string `yaml:"auth,omitempty"`
}

// LoadConfig reads and unmarshals the orbit.yaml file
func LoadConfig(path string) (*OrbitConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg OrbitConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}