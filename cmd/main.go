package main

import (
	"fmt"
	"os"

	"wheres-my-pizza/internal/app"
	"wheres-my-pizza/internal/app/config"
	"wheres-my-pizza/internal/shared/logger"
	"wheres-my-pizza/pkg/env"
)

func main() {
	logger.Init()
	env.LoadEnvFile(".env")

	config := config.LoadConfig()

	app := app.NewApp(config)

	if err := app.Run(); err != nil {
		logger.Log.Error(fmt.Sprintf("Failed to run app: %v", err))
		os.Exit(1)
	}

	if err := app.Init(); err != nil {
		logger.Log.Error(fmt.Sprintf("Failed to initialize app: %v", err))
		os.Exit(1)
	}

	// rabbit, err := rabbitmq.New(config.BrokerConfig)
	// if err != nil {
	// 	fmt.Println(err.Error())
	// 	os.Exit(1)
	// }

	// db := postgres.NewDB(config.DB)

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
