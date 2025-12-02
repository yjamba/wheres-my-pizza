package app

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	amqp "github.com/rabbitmq/amqp091-go"

	service "wheres-my-pizza/internal/notification/services"
	"wheres-my-pizza/internal/shared/broker"
	"wheres-my-pizza/internal/shared/broker/messages"
	"wheres-my-pizza/internal/shared/broker/rabbitmq"
)

type NotificationApp struct {
	rmq    *rabbitmq.RMQ
	logger *slog.Logger
}

func NewNotificationApp(brokerConfig *broker.BrokerConfig, logger *slog.Logger) (*NotificationApp, error) {
	rmq, err := rabbitmq.New(brokerConfig)
	if err != nil {
		logger.Error("rabbitmq_connection_failed",
			slog.String("action", "rabbitmq_connection_failed"),
			slog.String("error", err.Error()),
		)
		return nil, err
	}

	logger.Info("rabbitmq_connected",
		slog.String("action", "rabbitmq_connected"),
		slog.String("message", "Connected to RabbitMQ"),
	)

	return &NotificationApp{
		rmq:    rmq,
		logger: logger,
	}, nil
}

func (app *NotificationApp) Run(ctx context.Context) error {
	// Declare fanout exchange
	if err := app.rmq.Ch.ExchangeDeclare(
		"notifications_fanout",
		amqp.ExchangeFanout,
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		app.logger.Error("exchange_declare_failed",
			slog.String("action", "exchange_declare_failed"),
			slog.String("error", err.Error()),
		)
		return err
	}

	if err := app.rmq.Ch.QueueBind(
		"notifications_queue",
		"",
		messages.NotificationExchange,
		false,
		nil,
	); err != nil {
		app.logger.Error("queue_bind_failed",
			slog.String("action", "queue_bind_failed"),
			slog.String("error", err.Error()),
		)
		return err
	}

	notificationService := service.NewNotificationService(app.logger)

	// Use existing ConsumeWithHandler method
	err := app.rmq.ConsumeWithHandler(
		"notifications_queue",
		"notification-subscriber",
		func(msg amqp.Delivery) error {
			return notificationService.ProcessStatusUpdate(msg.Body)
		},
	)
	if err != nil {
		return err
	}

	app.logger.Info("service_started",
		slog.String("action", "service_started"),
		slog.String("message", "Notification subscriber started and listening for messages"),
	)

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	app.logger.Info("graceful_shutdown",
		slog.String("action", "graceful_shutdown"),
		slog.String("message", "Shutting down notification subscriber"),
	)

	return nil
}

func (app *NotificationApp) Close() error {
	return app.rmq.Close()
}
