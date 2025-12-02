package commands

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"strconv"

	"wheres-my-pizza/internal/order/handlers"
	"wheres-my-pizza/internal/order/handlers/middleware"
	"wheres-my-pizza/internal/order/repository"
	"wheres-my-pizza/internal/order/services"
	"wheres-my-pizza/internal/shared/broker/rabbitmq"
	"wheres-my-pizza/internal/shared/postgres"
)

type OrderCommand struct {
	db     *postgres.DB
	rabbit *rabbitmq.RMQ
	logger *slog.Logger

	server *handlers.Server

	port          string
	maxConcurrent int
}

func NewOrderCommand(db *postgres.DB, rabbit *rabbitmq.RMQ, logger *slog.Logger) CLICommand {
	return &OrderCommand{
		db:     db,
		rabbit: rabbit,
		logger: logger,
	}
}

// Init implements CLICommand.
func (o *OrderCommand) Init(flagSet *flag.FlagSet) error {
	port := flagSet.Int("port", 3000, "Port to run the order service on")
	maxConcurrent := flagSet.Int("max-concurrent", 50, "Maximum number of concurrent orders to process")

	if *port < 0 || *port > 65535 {
		return fmt.Errorf("invalid port number: %d", *port)
	}

	if *maxConcurrent <= 0 {
		return fmt.Errorf("max-concurrent must be greater than 0")
	}

	o.port = strconv.Itoa(*port)
	o.maxConcurrent = *maxConcurrent

	if o.port == "" {
		o.port = "3000"
	}

	statusRepo := repository.NewStatusLogRepository(o.db, o.logger)
	orderRepo := repository.NewOrderRepository(o.db, statusRepo)
	orderService := services.NewOrderService(orderRepo, o.rabbit, o.logger)

	handler := handlers.NewOrderHandler(orderService)
	middleware := middleware.NewMiddlewareChain(
		middleware.JsonValidateMiddleware,
		middleware.NewConcurrencyLimiter(o.maxConcurrent).Middleware,
	)

	routes := handlers.NewRouteHandler(handler, middleware)
	o.server = handlers.NewServer(routes, o.port)

	return nil
}

// Execute implements CLICommand.
func (o *OrderCommand) Execute(ctx context.Context) error {
	o.logger.Info(
		"",
		slog.String("action", "service_started"),
		slog.String("message", fmt.Sprintf("Order Service started %s", o.port)),
		slog.Group("details", slog.String("port", o.port), slog.Int("max_concurrent", o.maxConcurrent)),
	)

	if err := o.server.StartServer(); err != nil {
		return fmt.Errorf("failed to start order service: %w", err)
	}

	return nil
}
