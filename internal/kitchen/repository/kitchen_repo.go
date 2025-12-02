package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"wheres-my-pizza/internal/kitchen/domain/models"
	"wheres-my-pizza/internal/kitchen/domain/ports"
	shared "wheres-my-pizza/internal/shared/postgres"
)

type KitchenRepository struct {
	db            *shared.DB
	statusLogRepo ports.StatusLogRepo
	logger        *slog.Logger
}

func NewKitchenRepository(db *shared.DB, statusLogRepo ports.StatusLogRepo, logger *slog.Logger) ports.KitchenRepository {
	return &KitchenRepository{
		db:            db,
		statusLogRepo: statusLogRepo,
		logger:        logger,
	}
}

func (k *KitchenRepository) UpdateWorkerProcessedOrders(ctx context.Context, workerID uint64, ordersProcessed int) error {
	query := `UPDATE workers SET orders_processed = $1 WHERE id = $2`
	tx, err := k.db.GetConn().BeginTx(ctx, nil)
	defer tx.Rollback()

	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	_, err = tx.ExecContext(ctx, query, ordersProcessed, workerID)
	if err != nil {
		return fmt.Errorf("failed to update worker processed order")
	}

	return tx.Commit()
}

func (k *KitchenRepository) GetOrderByNumber(ctx context.Context, orderNumber string) (*models.Order, error) {
	query := `
	SELECT id, number, customer_name, type, status, processed_by, completed_at, total_amount, priority
	FROM orders
	WHERE number = $1`

	var order models.Order
	err := k.db.GetConn().QueryRowContext(ctx, query, orderNumber).Scan(
		&order.ID,
		&order.Number,
		&order.CustomerName,
		&order.Type,
		&order.Status,
		&order.ProcessedBy,
		&order.CompletedAt,
		&order.TotalAmount,
		&order.Priority,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("order not found: %s", orderNumber)
		}
		return nil, fmt.Errorf("failed to fetch order: %w", err)
	}

	return &order, nil
}

func (k *KitchenRepository) UpdateOrderStatus(ctx context.Context, orderID uint64, status string, processedBy string) error {
	tx, err := k.db.GetConn().BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	updateQuery := `
	UPDATE orders
	SET status = $1, processed_by = $2, updated_at = now()
	WHERE id = $3`

	_, err = tx.ExecContext(ctx, updateQuery, status, processedBy, orderID)
	if err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}

	log := &models.OrderStatusLog{
		OrderID:   orderID,
		Status:    status,
		ChangedBy: "kitchen-service",
		ChangeAt:  time.Now(),
		Notes:     "",
	}

	if err := k.statusLogRepo.SaveWithTx(ctx, tx, log); err != nil {
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (k *KitchenRepository) RegisterWorker(ctx context.Context, worker *models.Worker) error {
	query := `
	INSERT INTO workers (name, type, status, last_seen, orders_processed)
	VALUES ($1, $2, $3, $4, $5)
	ON CONFLICT (name) DO UPDATE
	SET status = EXCLUDED.status, last_seen = EXCLUDED.last_seen
	RETURNING id`

	err := k.db.GetConn().QueryRowContext(ctx, query,
		worker.Name,
		worker.Type,
		worker.Status,
		time.Now(),
		0,
	).Scan(&worker.ID)
	if err != nil {
		return fmt.Errorf("failed to register worker: %w", err)
	}

	return nil
}

func (k *KitchenRepository) GetWorkerByName(ctx context.Context, name string) (*models.Worker, error) {
	query := `
	SELECT id, name, type, status, last_seen, orders_processed
	FROM workers
	WHERE name = $1`

	var worker models.Worker
	err := k.db.GetConn().QueryRowContext(ctx, query, name).Scan(
		&worker.ID,
		&worker.Name,
		&worker.Type,
		&worker.Status,
		&worker.LastSeen,
		&worker.OrdersProcessed,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("worker not found: %s", name)
		}
		return nil, fmt.Errorf("failed to fetch worker: %w", err)
	}

	return &worker, nil
}

func (k *KitchenRepository) UpdateWorkerHeartbeat(ctx context.Context, workerID uint64) error {
	query := `
	UPDATE workers
	SET last_seen = now(), status = 'online'
	WHERE id = $1`

	_, err := k.db.GetConn().ExecContext(ctx, query, workerID)
	if err != nil {
		return fmt.Errorf("failed to update worker heartbeat: %w", err)
	}

	return nil
}

func (k *KitchenRepository) UpdateWorkerOffline(ctx context.Context, workerID uint64) error {
	query := `
	UPDATE workers
	SET status = 'offline', last_seen = now()
	WHERE id = $1`

	_, err := k.db.GetConn().ExecContext(ctx, query, workerID)
	if err != nil {
		return fmt.Errorf("failed to update worker offline: %w", err)
	}

	return nil
}
