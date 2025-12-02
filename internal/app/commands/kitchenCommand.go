package commands

import (
	"context"
	"flag"
	"fmt"
	"log/slog"

	"wheres-my-pizza/internal/kitchen/repository"
	"wheres-my-pizza/internal/kitchen/service"
	"wheres-my-pizza/internal/kitchen/worker"
	"wheres-my-pizza/internal/shared/broker/rabbitmq"
	"wheres-my-pizza/internal/shared/postgres"
)

type orderTypes []string

func (s *orderTypes) String() string {
	return fmt.Sprintf("%v", *s)
}

func (s *orderTypes) Set(value string) error {
	fmt.Println("Set called with:", value)
	if value != "dine_in" && value != "takeout" && value != "delivery" {
		return fmt.Errorf("invalid order type: %s", value)
	}
	*s = append(*s, value)
	return nil
}

type KitchenCommand struct {
	db     *postgres.DB
	rabbit *rabbitmq.RMQ
	logger *slog.Logger

	workerName string
	orderTypes orderTypes

	heartbeatInterval int
	prefetch          int

	service *service.KitchenService
	worker  *worker.KitchenWorker
}

func NewKitchenCommand(db *postgres.DB, rabbit *rabbitmq.RMQ, logger *slog.Logger) CLICommand {
	return &KitchenCommand{
		db:     db,
		rabbit: rabbit,
		logger: logger,
	}
}

// Init implements CLICommand.
func (k *KitchenCommand) Init(flagSet *flag.FlagSet) error {
	flagSet.StringVar(&k.workerName, "worker-name", "kitchen-worker-1", "Name of the kitchen worker")
	flagSet.IntVar(&k.heartbeatInterval, "heartbeat-interval", 30, "Heartbeat interval in seconds")
	flagSet.IntVar(&k.prefetch, "prefetch", 1, "Number of orders to prefetch")
	flagSet.Var(&k.orderTypes, "order-types", "Type of orders to process (can be specified multiple times)")

	statusRepo := repository.NewStatusLogRepository(k.db, k.logger)
	kitchenRepo := repository.NewKitchenRepository(k.db, statusRepo, k.logger)

	k.service = service.NewKitchenService(
		kitchenRepo,
		k.rabbit,
		k.logger,
	)

	return nil
}

// Execute implements CLICommand.
func (k *KitchenCommand) Execute(ctx context.Context) error {
	if k.heartbeatInterval <= 0 {
		return fmt.Errorf("heartbeat-interval must be greater than 0")
	}
	if k.prefetch <= 0 {
		return fmt.Errorf("prefetch must be greater than 0")
	}

	k.worker = worker.NewKitchenWorker(
		k.service,
		k.rabbit.Ch,
		k.logger,
		k.workerName,
		k.orderTypes,
	)

	if err := k.worker.Start(ctx, k.prefetch, k.heartbeatInterval); err != nil {
		return err
	}

	return nil
}
