package main

import (
	"context"

	"github.com/durachyo/personal-website/internal"
	"github.com/durachyo/personal-website/pkg/cmd"
)

func main() {
	shutdownLogging := internal.SetupLogging(context.Background())
	defer shutdownLogging()

	cmd.Execute()
}
