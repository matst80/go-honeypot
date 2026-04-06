package main

import (
	"encoding/json"
	"os"
)

type Config struct {
	Ports           []int  `json:"ports"`
	LogFile         string `json:"log_file"`
	ReadTimeoutSecs int    `json:"read_timeout_secs"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// Default read timeout if not set
	if cfg.ReadTimeoutSecs == 0 {
		cfg.ReadTimeoutSecs = 5
	}

	return &cfg, nil
}
