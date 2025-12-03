package ports

import (
	"context"

	"wheres-my-pizza/internal/order/domain/models"
)

type OrderRepository interface {
	Save(ctx context.Context, order *models.Order) (string, error)
	GetByID(ctx context.Context, id string) (*models.Order, error)
	CheckIsTableAvailable(ctx context.Context, table int) (bool, error)
}
