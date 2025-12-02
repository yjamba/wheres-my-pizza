package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"wheres-my-pizza/internal/kitchen/service"
	"wheres-my-pizza/internal/shared/broker/messages"

	amqp "github.com/rabbitmq/amqp091-go"
)

type KitchenWorker struct {
	kitchenService  *service.KitchenService
	consumer        *amqp.Channel
	logger          *slog.Logger
	workerName      string
	orderTypes      []string
	heartbeatTicker *time.Ticker
	mu              sync.Mutex
	currentOrder    *messages.OrderMessage
}

func NewKitchenWorker(
	kitchenService *service.KitchenService,
	consumer *amqp.Channel,
	logger *slog.Logger,
	workerName string,
	orderTypes []string,
) *KitchenWorker {
	return &KitchenWorker{
		kitchenService: kitchenService,
		consumer:       consumer,
		logger:         logger,
		workerName:     workerName,
		orderTypes:     orderTypes,
	}
}

func (w *KitchenWorker) Start(ctx context.Context, prefetch int, heartbeatInterval int) error {
	// Register worker
	if err := w.kitchenService.RegisterWorker(ctx, w.workerName, w.orderTypes); err != nil {
		return err
	}

	// Declare queue
	queue, err := w.consumer.QueueDeclare(
		"kitchen_queue",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}

	// Bind queue to exchange
	if err := w.consumer.QueueBind(
		queue.Name,
		"kitchen.*.*",
		"orders_topic",
		false,
		nil,
	); err != nil {
		return fmt.Errorf("failed to bind queue: %w", err)
	}

	// Set QoS
	if err := w.consumer.Qos(prefetch, 0, false); err != nil {
		return fmt.Errorf("failed to set QoS: %w", err)
	}

	// Start heartbeat
	w.heartbeatTicker = time.NewTicker(time.Duration(heartbeatInterval) * time.Second)
	go w.heartbeatLoop(ctx)

	// Start consuming
	messages, err := w.consumer.Consume(
		queue.Name,
		w.workerName,
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to start consuming: %w", err)
	}

	// Handle signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	for {
		select {
		case <-ctx.Done():
			return w.Shutdown(ctx)
		case <-sigChan:
			return w.Shutdown(ctx)
		case msg := <-messages:
			w.handleMessage(ctx, msg)
		}
	}
}

func (w *KitchenWorker) handleMessage(ctx context.Context, msg amqp.Delivery) {
	w.mu.Lock()
	w.currentOrder = &messages.OrderMessage{}
	w.mu.Unlock()

	if err := json.Unmarshal(msg.Body, w.currentOrder); err != nil {
		w.logger.Error("message_parse_failed",
			slog.String("action", "message_parse_failed"),
			slog.String("error", err.Error()),
		)
		msg.Nack(false, false)
		return
	}

	if err := w.kitchenService.ProcessOrder(ctx, w.currentOrder, w.orderTypes); err != nil {
		if strings.Contains(err.Error(), "order type not handled") {
			msg.Nack(false, true)
			return
		}
		w.logger.Error("message_processing_failed",
			slog.String("action", "message_processing_failed"),
			slog.String("error", err.Error()),
		)
		msg.Nack(false, true)
		return
	}

	msg.Ack(false)

	w.mu.Lock()
	w.currentOrder = nil
	w.mu.Unlock()
}

func (w *KitchenWorker) heartbeatLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			w.heartbeatTicker.Stop()
			return
		case <-w.heartbeatTicker.C:
			if err := w.kitchenService.SendHeartbeat(ctx); err != nil {
				w.logger.Error("heartbeat_error",
					slog.String("action", "heartbeat_error"),
					slog.String("error", err.Error()),
				)
			}
		}
	}
}

func (w *KitchenWorker) Shutdown(ctx context.Context) error {
	w.logger.Info("graceful_shutdown",
		slog.String("action", "graceful_shutdown"),
		slog.String("worker_name", w.workerName),
	)

	if w.heartbeatTicker != nil {
		w.heartbeatTicker.Stop()
	}

	if err := w.kitchenService.Shutdown(ctx); err != nil {
		return err
	}

	return nil
}
