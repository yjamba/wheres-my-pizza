package commands

import (
	"context"
	"flag"
	"log/slog"
	"wheres-my-pizza/internal/notification/app"
	"wheres-my-pizza/internal/shared/broker"
)

type NotificationCommand struct {
	rabbit *broker.BrokerConfig
	logger *slog.Logger

	app *app.NotificationApp
}

func NewNotificationCommand(brokerConfig *broker.BrokerConfig, logger *slog.Logger) CLICommand {
	return &NotificationCommand{
		rabbit: brokerConfig,
		logger: logger,
	}
}

// Init implements CLICommand.
func (n *NotificationCommand) Init(*flag.FlagSet) error {
	app, err := app.NewNotificationApp(n.rabbit, n.logger)
	if err != nil {
		return err
	}

	n.app = app

	return nil
}

// Execute implements CLICommand.
func (n *NotificationCommand) Execute(ctx context.Context) error {
	return n.app.Run(ctx)
}
