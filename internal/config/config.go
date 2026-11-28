package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Stockfish StockfishConfig `yaml:"stockfish"`
}

type StockfishConfig struct {
	Path  string `yaml:"path"`
	Depth int    `yaml:"depth"`
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}
