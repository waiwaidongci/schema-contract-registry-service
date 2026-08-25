package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	HTTPAddr        string
	ShutdownSeconds int
	Environment     string
}

func Load(path string) Config {
	c := Config{HTTPAddr: ":8099", ShutdownSeconds: 10, Environment: "development"}
	if v := os.Getenv("SCHEMA_HTTP_ADDR"); v != "" {
		c.HTTPAddr = v
	}
	if v := os.Getenv("SCHEMA_ENV"); v != "" {
		c.Environment = v
	}
	if v := os.Getenv("SCHEMA_SHUTDOWN_SECONDS"); v != "" {
		if n, e := strconv.Atoi(v); e == nil {
			c.ShutdownSeconds = n
		}
	}
	return c
}
func (c Config) Validate() error {
	if strings.TrimSpace(c.HTTPAddr) == "" {
		return &ConfigError{"HTTP address is empty"}
	}
	if c.ShutdownSeconds < 1 {
		return &ConfigError{"shutdown seconds must be positive"}
	}
	return nil
}

type ConfigError struct{ Message string }

func (e *ConfigError) Error() string { return e.Message }
