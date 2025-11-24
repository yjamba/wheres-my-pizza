package main

import (
	"fmt"
	"os"

	"wheres-my-pizza/internal/order/handlers"
	"wheres-my-pizza/internal/order/handlers/middleware"
	"wheres-my-pizza/internal/order/repository"
	"wheres-my-pizza/internal/order/services"
	"wheres-my-pizza/internal/shared/broker/rabbitmq"
	"wheres-my-pizza/internal/shared/logger"
	"wheres-my-pizza/internal/shared/postgres"
)

func main() {
	const postgresConnectionString = "postgres://wheres-my-pizza:wheresmypizza@localhost:5432/wheres-my-pizza-db?sslmode=disable"
	const rabbitmqConnectionString = "amqp://wheres-my-pizza:wheresmypizza@localhost:5672/%2F"

	rabbit, err := rabbitmq.New(rabbitmqConnectionString)
	if err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	db := postgres.NewDB(postgresConnectionString)

	if err := db.Connect(); err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	logger.Init()

	statusRep := repository.NewStatusLogRepository(db, logger.Log)
	orderRepo := repository.NewOrderRepository(db, statusRep)
	orderService := services.NewOrderService(orderRepo, rabbit, logger.Log)

	handler := handlers.NewOrderHandler(orderService)
	middleware := middleware.NewConcurrencyLimiter(50)
	routes := handlers.NewRouteHandler(handler, middleware)
	server := handlers.NewServer(routes, "8080")

	if err := server.StartServer(); err != nil {
		os.Exit(1)
	}
}
