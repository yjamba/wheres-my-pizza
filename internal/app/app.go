package app

import (
	"flag"
	"fmt"
	"io"
	"os"
	"wheres-my-pizza/internal/app/commnads"
	"wheres-my-pizza/internal/app/config"

	"wheres-my-pizza/internal/shared/broker/rabbitmq"
	"wheres-my-pizza/internal/shared/logger"
	"wheres-my-pizza/internal/shared/postgres"
)

type App struct {
	config *config.Config

	db       *postgres.DB
	rabbitMq *rabbitmq.RMQ
}

func NewApp(config *config.Config) *App {
	return &App{
		config: config,
	}
}

func (a *App) Init() error {
	a.db = postgres.NewDB(a.config.DB)
	logger.Log.Info("Connecting to the database...")
	if err := a.db.Connect(); err != nil {
		return err
	}

	rabbitMq, err := rabbitmq.New(a.config.BrokerConfig)
	logger.Log.Info("Connecting to RabbitMQ...")
	if err != nil {
		return err
	}
	a.rabbitMq = rabbitMq

	return nil
}

func (a *App) Run() error {
	if len(os.Args) < 2 {
		return fmt.Errorf("usage: %s --mode=<order-service|kitchen-service> [args...]", os.Args[0])
	}

	modeFlag := flag.NewFlagSet("mode", flag.ContinueOnError)
	modeFlag.SetOutput(io.Discard)
	mode := modeFlag.String("mode", "", "Mode to run the application in (e.g., 'order-service', 'kitchen-service')")

	if err := modeFlag.Parse(os.Args[1:2]); err != nil {
		return err
	}

	if *mode == "" {
		return fmt.Errorf("mode is empty; usage: --mode=<order-service|kitchen-service> [args...]")
	}

	var command commnads.CLICommand

	switch *mode {
	case "order-service":
		command = commnads.NewOrderCommand(a.db, a.rabbitMq, logger.Log)
	case "kitchen-service":
		// Initialize and run kitchen service
	case "tracking-service":
		command = commnads.NewTrackingCommand(a.db, logger.Log)
	default:
		return fmt.Errorf("unknown mode: %s", *mode)
	}

	flagSet := flag.NewFlagSet(*mode, flag.ExitOnError)
	command.Init(flagSet)

	if err := flagSet.Parse(os.Args[2:]); err != nil {
		return err
	}

	if err := command.Execute(); err != nil {
		logger.Log.Error("Error executing command: " + err.Error())
		return err
	}

	return nil
}
