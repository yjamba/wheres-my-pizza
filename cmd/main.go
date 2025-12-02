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
	ctx := context.Background()
	env.LoadEnvFile(".env")

	config := config.LoadConfig()

	app := app.NewApp(config)

	if err := app.Init(); err != nil {
		logger.Error(fmt.Sprintf("Failed to initialize app: %v", err))
		os.Exit(1)
	}

	if err := app.Run(ctx); err != nil {
		logger.Error(fmt.Sprintf("Failed to run app: %v", err))
		os.Exit(1)
	}

	// if err := db.Connect(); err != nil {
	// 	fmt.Println(err.Error())
	// 	os.Exit(1)
	// }

	// statusRep := repository.NewStatusLogRepository(db, logger.Log)
	// orderRepo := repository.NewOrderRepository(db, statusRep)

	// orderService := services.NewOrderService(orderRepo, rabbit, logger.Log)
	// handler := handlers.NewOrderHandler(orderService)
	// middleware := middleware.NewConcurrencyLimiter(50)
	// routes := handlers.NewRouteHandler(handler, middleware)
	// server := handlers.NewServer(routes, "8080")

	// if err := server.StartServer(); err != nil {
	// 	os.Exit(1)
	// }
}
