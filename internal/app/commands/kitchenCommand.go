package commands

import (
	"flag"
	"fmt"
	"log/slog"
	"wheres-my-pizza/internal/shared/broker/rabbitmq"
	"wheres-my-pizza/internal/shared/postgres"
)

type stringSlice []string

func (s *stringSlice) String() string {
	return ""
}

func (s *stringSlice) Set(value string) error {
	*s = append(*s, value)
	return nil
}

type KitchenCommand struct {
	db     *postgres.DB
	rabbit *rabbitmq.RMQ
	logger *slog.Logger

	workerName string
	orderTypes []string

	heartbeatInterval int
	prefetch          int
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
	flagSet.IntVar(&k.heartbeatInterval, "heartbeat-interval", 10, "Heartbeat interval in seconds")
	flagSet.IntVar(&k.prefetch, "prefetch", 5, "Number of orders to prefetch")

	var orderTypes stringSlice
	flagSet.Var(&orderTypes, "order-type", "Type of orders to process (can be specified multiple times)")

	k.orderTypes = orderTypes

	fmt.Println(k.orderTypes)

	return nil
}

// Execute implements CLICommand.
func (k *KitchenCommand) Execute() error {
	return nil
}
