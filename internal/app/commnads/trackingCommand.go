package commnads

import (
	"flag"
	"wheres-my-pizza/internal/shared/logger"
	"wheres-my-pizza/internal/tracking/domain/ports"
	"wheres-my-pizza/internal/tracking/handler"
	"wheres-my-pizza/internal/tracking/handler/handlers"
	"wheres-my-pizza/internal/tracking/services"
)

type TrackingCommand struct {
	server *handler.Server

	orderRepo  ports.OrderRepository
	workerRepo ports.WorkerRepository

	port string
}

func NewTrackingCommand(orderRepo ports.OrderRepository) CLICommand {
	return &TrackingCommand{
		orderRepo: orderRepo,
	}
}

// Init implements CLICommand.
func (t *TrackingCommand) Init(flagSet *flag.FlagSet) error {
	flagSet.StringVar(&t.port, "port", "8080", "Port to run the tracking server on")

	workerService := services.NewWorkerService()

	orderHandler := handlers.NewOrderHandler(t.orderRepo)
	workerHandler := handlers.NewWorkerHandler(workerService)

	routes := handler.NewRouteHandler(orderHandler, workerHandler)

	t.server = handler.NewServer(routes, t.port)

	return nil
}

// Execute implements CLICommand.
func (t *TrackingCommand) Execute() error {
	logger.Log.Info("Starting tracking server on port " + t.port)
	if err := t.server.StartServer(); err != nil {
		return err
	}

	return nil
}
