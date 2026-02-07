package main

import (
	"context"

	"url-shortener/internal/app"
	"url-shortener/internal/config"
)

func main() {
	ctx := context.Background()
	cfg := config.MustLoadConfig()

	app.Run(ctx, cfg)

}
