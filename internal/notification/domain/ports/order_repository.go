package ports

import (
	"context"
	"wheres-my-pizza/internal/notification/domain/models"
)

type OrderRepository interface {
	Get(ctx context.Context, orderNumber string) (models.Order, error)
}
