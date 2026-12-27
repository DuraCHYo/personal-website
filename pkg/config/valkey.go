package config

import (
	"os"
	"strconv"
)

type ValkeyConfig struct {
	Addr     string
	Username string
	Password string
	DBNumber int
}

func NewValkeyConfigFromEnv() ValkeyConfig {
	cfg := ValkeyConfig{
		Addr: "localhost:6379",
	}
	if addr := os.Getenv("VALKEY_ADDR"); addr != "" {
		cfg.Addr = addr
	}
	cfg.Username = os.Getenv("VALKEY_USERNAME")
	cfg.Password = os.Getenv("VALKEY_PASSWORD")
	if db, err := strconv.Atoi(os.Getenv("VALKEY_DB")); err == nil {
		cfg.DBNumber = db
	}
	return cfg
}
