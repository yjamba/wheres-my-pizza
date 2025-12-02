package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"wheres-my-pizza/internal/kitchen/domain/models"
	"wheres-my-pizza/internal/kitchen/domain/ports"
	"wheres-my-pizza/internal/shared/broker/messages"
)

const (
	CookingTimeDineIn   = 8 * time.Second
	CookingTimeTakeout  = 10 * time.Second
	CookingTimeDelivery = 12 * time.Second
)

type KitchenService struct {
	repo         ports.KitchenRepository
	publisher    ports.Publisher
	logger       *slog.Logger
	activeOrders map[string]struct{}
	mu           sync.Mutex
	worker       *models.Worker
}

func NewKitchenService(
	repo ports.KitchenRepository,
	publisher ports.Publisher,
	logger *slog.Logger,
) *KitchenService {
	return &KitchenService{
		repo:         repo,
		publisher:    publisher,
		logger:       logger,
		activeOrders: make(map[string]struct{}),
	}
}

func (s *KitchenService) RegisterWorker(ctx context.Context, workerName string, orderTypes []string) error {
	existingWorker, err := s.repo.GetWorkerByName(ctx, workerName)
	if err == nil && existingWorker.Status == "online" {
		s.logger.Error("worker_registration_failed",
			slog.String("action", "worker_registration_failed"),
			slog.String("worker_name", workerName),
			slog.String("message", "worker is already online"),
		)
		return errors.New("worker already online")
	}

	worker := &models.Worker{
		Name:     workerName,
		Type:     "general",
		Status:   "online",
		LastSeen: time.Now(),
	}

	if len(orderTypes) > 0 {
		worker.Type = fmt.Sprintf("specialist_%s", orderTypes[0])
	}

	if err := s.repo.RegisterWorker(ctx, worker); err != nil {
		s.logger.Error("worker_registration_failed",
			slog.String("action", "worker_registration_failed"),
			slog.String("error", err.Error()),
		)
		return err
	}

	s.worker = worker
	s.logger.Info("worker_registered",
		slog.String("action", "worker_registered"),
		slog.String("worker_name", workerName),
		slog.String("worker_type", worker.Type),
	)

	return nil
}

func (s *KitchenService) CanHandleOrderType(orderType string, allowedTypes []string) bool {
	if len(allowedTypes) == 0 {
		return true
	}

	for _, t := range allowedTypes {
		if t == orderType {
			return true
		}
	}
	return false
}

func (s *KitchenService) ProcessOrder(
	ctx context.Context,
	msg *messages.OrderMessage,
	allowedTypes []string,
) error {
	// Check order type specialization
	if !s.CanHandleOrderType(msg.OrderType, allowedTypes) {
		return errors.New("order type not handled by this worker")
	}

	// Check idempotency
	s.mu.Lock()
	if _, exists := s.activeOrders[msg.OrderNumber]; exists {
		s.mu.Unlock()
		s.logger.Debug("order_already_processing",
			slog.String("action", "order_already_processing"),
			slog.String("order_number", msg.OrderNumber),
		)
		return nil
	}
	s.activeOrders[msg.OrderNumber] = struct{}{}
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.activeOrders, msg.OrderNumber)
		s.mu.Unlock()
	}()

	// Get order from database
	order, err := s.repo.GetOrderByNumber(ctx, msg.OrderNumber)
	if err != nil {
		s.logger.Error("db_order_fetch_failed",
			slog.String("action", "db_order_fetch_failed"),
			slog.String("error", err.Error()),
		)
		return err
	}

	// Update status to cooking
	if err := s.repo.UpdateOrderStatus(ctx, order.ID, "cooking", s.worker.Name); err != nil {
		s.logger.Error("db_transaction_failed",
			slog.String("action", "db_transaction_failed"),
			slog.String("error", err.Error()),
		)
		return err
	}

	s.logger.Debug("order_processing_started",
		slog.String("action", "order_processing_started"),
		slog.String("order_number", msg.OrderNumber),
		slog.String("worker_name", s.worker.Name),
	)

	// Publish status update - cooking
	if err := s.publishStatusUpdate(msg.OrderNumber, "received", "cooking"); err != nil {
		s.logger.Error("rabbitmq_publish_failed",
			slog.String("action", "rabbitmq_publish_failed"),
			slog.String("error", err.Error()),
		)
	}

	// Simulate cooking time
	cookingTime := s.GetCookingTime(msg.OrderType)
	time.Sleep(cookingTime)

	// Update status to ready
	if err := s.repo.UpdateOrderStatus(ctx, order.ID, "ready", s.worker.Name); err != nil {
		s.logger.Error("db_transaction_failed",
			slog.String("action", "db_transaction_failed"),
			slog.String("error", err.Error()),
		)
		return err
	}

	s.worker.OrdersProcessed++

	if err := s.repo.UpdateWorkerProcessedOrders(ctx, s.worker.ID, s.worker.OrdersProcessed); err != nil {
		s.logger.Error("db_transaction_failed",
			slog.String("action", "db_transaction_failed"),
			slog.String("error", err.Error()),
		)
		return err
	}

	// Publish status update - ready
	if err := s.publishStatusUpdate(msg.OrderNumber, "cooking", "ready"); err != nil {
		s.logger.Error("rabbitmq_publish_failed",
			slog.String("action", "rabbitmq_publish_failed"),
			slog.String("error", err.Error()),
		)
	}

	s.logger.Debug("order_completed",
		slog.String("action", "order_completed"),
		slog.String("order_number", msg.OrderNumber),
		slog.String("worker_name", s.worker.Name),
	)

	return nil
}

func (s *KitchenService) GetCookingTime(orderType string) time.Duration {
	switch orderType {
	case "dine_in":
		return CookingTimeDineIn
	case "takeout":
		return CookingTimeTakeout
	case "delivery":
		return CookingTimeDelivery
	default:
		return CookingTimeTakeout
	}
}

func (s *KitchenService) SendHeartbeat(ctx context.Context) error {
	if s.worker == nil {
		return errors.New("worker not registered")
	}

	if err := s.repo.UpdateWorkerHeartbeat(ctx, s.worker.ID); err != nil {
		s.logger.Error("heartbeat_failed",
			slog.String("action", "heartbeat_failed"),
			slog.String("error", err.Error()),
		)
		return err
	}

	s.logger.Debug("heartbeat_sent",
		slog.String("action", "heartbeat_sent"),
		slog.String("worker_name", s.worker.Name),
	)

	return nil
}

func (s *KitchenService) Shutdown(ctx context.Context) error {
	if s.worker == nil {
		return nil
	}

	if err := s.repo.UpdateWorkerOffline(ctx, s.worker.ID); err != nil {
		s.logger.Error("shutdown_failed",
			slog.String("action", "shutdown_failed"),
			slog.String("error", err.Error()),
		)
		return err
	}

	s.logger.Info("graceful_shutdown",
		slog.String("action", "graceful_shutdown"),
		slog.String("worker_name", s.worker.Name),
	)

	return nil
}

func (s *KitchenService) publishStatusUpdate(orderNumber, oldStatus, newStatus string) error {
	message := map[string]interface{}{
		"order_number":         orderNumber,
		"old_status":           oldStatus,
		"new_status":           newStatus,
		"changed_by":           s.worker.Name,
		"timestamp":            time.Now().Format(time.RFC3339),
		"estimated_completion": time.Now().Add(s.GetCookingTime("takeout")).Format(time.RFC3339),
	}

	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	return s.publisher.Publish("notifications_fanout", "", data)
}
