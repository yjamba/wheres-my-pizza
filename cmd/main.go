package main

import (
	"context"
	"fmt"
	"os"

	"wheres-my-pizza/internal/app"
	"wheres-my-pizza/internal/app/config"
	"wheres-my-pizza/internal/shared/logger"
	"wheres-my-pizza/pkg/env"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	env.LoadEnvFile(".env")

	config := config.LoadConfig()

	app := app.NewApp(config)

	if err := app.Init(); err != nil {
		logger.Error(fmt.Sprintf("Failed to initialize app: %v", err))
		os.Exit(1)
	}

	if err := app.Run(ctx); err != nil {
		logger.Error(fmt.Sprintf("Failed to run app: %v", err))
		cancel()
	}
}
