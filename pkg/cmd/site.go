package cmd

import (
	"context"

	"github.com/durachyo/personal-website/pkg/web"
)

func Execute(ctx context.Context) error {
	return web.Run(ctx)
}
