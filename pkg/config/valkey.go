package config

import (
	"log/slog"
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
	if rawDB := os.Getenv("VALKEY_DB"); rawDB != "" {
		db, err := strconv.Atoi(rawDB)
		if err != nil {
			slog.Warn("Invalid VALKEY_DB, using default database", "value", rawDB, "error", err)
		} else {
			cfg.DBNumber = db
		}
	}
	return cfg
}
