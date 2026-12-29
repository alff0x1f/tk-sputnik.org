// Package config reads the server settings from environment variables.
package config

import "errors"

const (
	defaultAddr     = ":8000"
	defaultMediaDir = "media"
)

type Config struct {
	Addr        string
	DatabaseURL string
	// MediaDir has the files that people add. The assets of the site are not there.
	MediaDir string
}

func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		Addr:        getenv("ADDR"),
		DatabaseURL: getenv("DATABASE_URL"),
		MediaDir:    getenv("MEDIA_DIR"),
	}
	if cfg.Addr == "" {
		cfg.Addr = defaultAddr
	}
	if cfg.MediaDir == "" {
		cfg.MediaDir = defaultMediaDir
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is not set")
	}
	return cfg, nil
}
