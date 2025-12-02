package app

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"

	"wheres-my-pizza/internal/app/commands"
	"wheres-my-pizza/internal/app/config"

	"wheres-my-pizza/internal/shared/broker/messages"
	"wheres-my-pizza/internal/shared/broker/rabbitmq"
	"wheres-my-pizza/internal/shared/logger"
	"wheres-my-pizza/internal/shared/postgres"
)

type App struct {
	config *config.Config

	db       *postgres.DB
	rabbitMq *rabbitmq.RMQ

	logger *slog.Logger

	service string
}

func NewApp(config *config.Config) *App {
	return &App{
		config: config,
	}
}

func (a *App) Init() error {
	modeFlag := flag.NewFlagSet("mode", flag.ContinueOnError)
	modeFlag.SetOutput(io.Discard)
	mode := modeFlag.String("mode", "", "Mode to run the application in (e.g., 'order-service', 'kitchen-service')")

	if err := modeFlag.Parse(os.Args[1:2]); err != nil {
		return err
	}

	a.service = *mode

	if a.service == "" {
		return fmt.Errorf("mode is empty; usage: --mode=<order-service|kitchen-service> [args...]")
	}

	a.logger = logger.InitWithService(a.service)

	if a.service == "order-service" || a.service == "kitchen-worker" || a.service == "tracking-service" {
		a.db = postgres.NewDB(a.config.DB)
		if err := a.db.Connect(); err != nil {
			a.logger.Error(
				"",
				slog.String("action", "db_connection_failed"),
				slog.String("message", err.Error()),
			)
			return err
		}
	}

	if a.service == "order-service" || a.service == "kitchen-worker" || a.service == "notification-subscriber" {
		logger.Info(
			"",
			slog.String("action", "db_connected"),
			slog.String("message", "Database connection established successfully"),
		)

		rabbitMq, err := rabbitmq.New(a.config.BrokerConfig)
		if err != nil {
			a.logger.Error(
				"",
				slog.String("action", "rabbitmq_connection_failed"),
				slog.String("message", err.Error()),
			)
			return err
		}
		a.logger.Info(
			"",
			slog.String("action", "rabbitmq_connected"),
			slog.String("message", "RabbitMQ connection established successfully"),
		)
		a.rabbitMq = rabbitMq

		if err := a.rabbitMq.DeclareExchange(messages.OrderExchange, "topic", true, false, false, false, nil); err != nil {
			a.logger.Error("failed to declare orders_topic exchange", slog.String("error", err.Error()))
			return err
		}

		if err := a.rabbitMq.DeclareExchange(messages.NotificationExchange, "fanout", true, false, false, false, nil); err != nil {
			a.logger.Error("failed to declare notifications_fanout exchange", slog.String("error", err.Error()))
			return err
		}
	}

	return nil
}

func (a *App) Run(ctx context.Context) error {
	if len(os.Args) < 2 {
		return fmt.Errorf("usage: %s --mode=<order-service|kitchen-service> [args...]", os.Args[0])
	}

	var command commands.CLICommand

	switch a.service {
	case "order-service":
		command = commands.NewOrderCommand(a.db, a.rabbitMq, a.logger)
	case "kitchen-worker":
		command = commands.NewKitchenCommand(a.db, a.rabbitMq, a.logger)
	case "tracking-service":
		command = commands.NewTrackingCommand(a.db, a.logger)
	case "notification-subscriber":
		command = commands.NewNotificationCommand(a.rabbitMq, a.logger)
	default:
		return fmt.Errorf("unknown mode: %s", a.service)
	}

	flagSet := flag.NewFlagSet(a.service, flag.ExitOnError)
	command.Init(flagSet)

	if err := flagSet.Parse(os.Args[2:]); err != nil {
		return err
	}

	if err := command.Execute(ctx); err != nil {
		a.logger.Error("Error executing command: " + err.Error())
		return err
	}

	return nil
}

func (a *App) Shutdown() error {
	if a.db != nil {
		return a.db.Close()
	}
	if a.rabbitMq != nil {
		return a.rabbitMq.Close()
	}

	return nil
}
