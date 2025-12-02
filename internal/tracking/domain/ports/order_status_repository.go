package ports

import (
	"context"

	"wheres-my-pizza/internal/tracking/domain/models"
)

type StatusLogRepository interface {
	Get(ctx context.Context, orderNumber string) ([]models.OrderHistory, error)
}
