package commands

import (
	"context"
	"flag"
	"fmt"
	"log/slog"

	"wheres-my-pizza/internal/shared/postgres"
	"wheres-my-pizza/internal/tracking/handler"
	"wheres-my-pizza/internal/tracking/handler/handlers"
	"wheres-my-pizza/internal/tracking/repository"
	"wheres-my-pizza/internal/tracking/services"
)

type TrackingCommand struct {
	server *handler.Server

	db     *postgres.DB
	logger *slog.Logger

	port string
}

func NewTrackingCommand(db *postgres.DB, logger *slog.Logger) CLICommand {
	return &TrackingCommand{
		db:     db,
		logger: logger,
	}
}

// Init implements CLICommand.
func (t *TrackingCommand) Init(flagSet *flag.FlagSet) error {
	flagSet.StringVar(&t.port, "port", "3002", "Port to run the tracking server on")

	orderRepo := repository.NewOrderRepository(t.db)
	orderStatusRepo := repository.NewOrderStatusRepository(t.db)
	workerRepo := repository.NewWorkerRepository(t.db)

	workerService := services.NewWorkerService(workerRepo)

	orderHandler := handlers.NewOrderHandler(orderRepo, orderStatusRepo, t.logger)
	workerHandler := handlers.NewWorkerHandler(workerService, t.logger)

	routes := handler.NewRouteHandler(orderHandler, workerHandler)

	t.server = handler.NewServer(routes, t.port)

	return nil
}

// Execute implements CLICommand.
func (t *TrackingCommand) Execute(ctx context.Context) error {
	t.logger.Info(
		"",
		slog.String("action", "service_started"),
		slog.String("message", fmt.Sprintf("Order Service started on port %s", t.port)),
	)
	if err := t.server.StartServer(); err != nil {
		return err
	}

	return nil
}
