package commands

import (
	"context"
	"flag"
	"log/slog"

	"wheres-my-pizza/internal/notification/app"
	"wheres-my-pizza/internal/shared/broker/rabbitmq"
)

type NotificationCommand struct {
	rabbit *rabbitmq.RMQ
	logger *slog.Logger

	app *app.NotificationApp
}

func NewNotificationCommand(rabbit *rabbitmq.RMQ, logger *slog.Logger) CLICommand {
	return &NotificationCommand{
		rabbit: rabbit,
		logger: logger,
	}
}

// Init implements CLICommand.
func (n *NotificationCommand) Init(*flag.FlagSet) error {
	n.app = app.NewNotificationApp(n.rabbit, n.logger)

	return nil
}

// Execute implements CLICommand.
func (n *NotificationCommand) Execute(ctx context.Context) error {
	return n.app.Run(ctx)
}
