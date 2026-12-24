package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/durachyo/personal-website/internal"
	"github.com/durachyo/personal-website/pkg/cmd"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	shutdownLogging := internal.SetupLogging(ctx)

	err := cmd.Execute(ctx)
	if err != nil {
		slog.Error("Application failed", "error", err)
	}
	shutdownLogging()

	if err != nil {
		os.Exit(1)
	}
}
