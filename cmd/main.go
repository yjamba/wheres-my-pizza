package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"wheres-my-pizza/internal/app"
	"wheres-my-pizza/internal/app/config"
	"wheres-my-pizza/internal/shared/logger"
	"wheres-my-pizza/pkg/env"
)

func main() {
	ctx := context.Background()
	env.LoadEnvFile(".env")

	config := config.LoadConfig()

	app := app.NewApp(config)

	if err := app.Init(); err != nil {
		logger.Error(fmt.Sprintf("Failed to initialize app: %v", err))
		os.Exit(1)
	}

	go func() {
		if err := app.Run(ctx); err != nil {
			logger.Error(fmt.Sprintf("Failed to run app: %v", err))
			os.Exit(1)
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	if err := app.Shutdown(); err != nil {
		logger.Error(fmt.Sprintf("Failed to shutdown app: %v", err))
		os.Exit(1)
	}

	logger.Info("", "action", "app_shutdown_complete", "message", "Application shutdown complete")
}
