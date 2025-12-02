package ports

import (
	"context"

	"wheres-my-pizza/internal/kitchen/domain/models"
)

type KitchenRepository interface {
	GetOrderByNumber(ctx context.Context, orderNumber string) (*models.Order, error)
	UpdateOrderStatus(ctx context.Context, orderID uint64, status string, processedBy string) error
	UpdateWorkerProcessedOrders(ctx context.Context, workerID uint64, ordersProcessed int) error
	RegisterWorker(ctx context.Context, worker *models.Worker) error
	GetWorkerByName(ctx context.Context, name string) (*models.Worker, error)
	UpdateWorkerHeartbeat(ctx context.Context, workerID uint64) error
	UpdateWorkerOffline(ctx context.Context, workerID uint64) error
}
