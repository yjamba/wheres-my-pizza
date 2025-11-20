package main

import (
	"fmt"
	"os"
	"wheres-my-pizza/internal/order/handlers"
	"wheres-my-pizza/internal/order/repository"
	"wheres-my-pizza/internal/order/services"
	"wheres-my-pizza/internal/shared/postgres"
)

func main() {
	const connectionString = "postgres://wheres-my-pizza:wheresmypizza@localhost:5432/wheres-my-pizza-db?sslmode=disable"

	db := postgres.NewDB(connectionString)
	defer db.Close()

	if err := db.Connect(); err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}

	orderRepo := repository.NewOrderRepository(db)
	orderService := services.NewOrderService(orderRepo, nil, nil)

	handler := handlers.NewOrderHandler(orderService)
	routes := handlers.NewRouteHandler(handler)
	server := handlers.NewServer(routes, "8080")

	if err := server.StartServer(); err != nil {
		os.Exit(1)
	}
}
