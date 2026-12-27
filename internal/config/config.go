// Package config reads the server settings from environment variables.
package config

import "errors"

const defaultAddr = ":8000"

type Config struct {
	Addr        string
	DatabaseURL string
}

func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		Addr:        getenv("ADDR"),
		DatabaseURL: getenv("DATABASE_URL"),
	}
	if cfg.Addr == "" {
		cfg.Addr = defaultAddr
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is not set")
	}
	return cfg, nil
}
