package internal

import (
	"log/slog"

	"github.com/joho/godotenv"
)

func init() {
	err := godotenv.Load(".env")
	if err != nil {
		slog.Warn("Warning: .env not found or error loading")
	}
}
