package config

import (
	"errors"
	"fmt"
	"os"
)

type PostboxConfig struct {
	Endpoint string
	Region   string
	From     string
}

type Config struct {
	Postbox PostboxConfig
}

func Load() (
	Config,
	error,
) {
	cfg := Config{
		Postbox: PostboxConfig{
			Endpoint: os.Getenv("POSTBOX_ENDPOINT"),
			Region:   os.Getenv("POSTBOX_REGION"),
			From:     os.Getenv("EMAIL_FROM"),
		},
	}

	if cfg.Postbox.Endpoint == "" {
		return Config{}, fmt.Errorf(
			"POSTBOX_ENDPOINT is required",
		)
	}

	if cfg.Postbox.Region == "" {
		return Config{}, errors.New(
			"POSTBOX_REGION is required",
		)
	}

	if cfg.Postbox.From == "" {
		return Config{}, fmt.Errorf(
			"EMAIL_FROM is required",
		)
	}

	return cfg, nil
}
