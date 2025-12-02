package ports

import (
	"context"
	"database/sql"

	"wheres-my-pizza/internal/order/domain/models"
)

type StatusRepository interface {
	Save(ctx context.Context, status *models.OrderStatusLog) error
	SaveWithTx(ctx context.Context, tx *sql.Tx, status *models.OrderStatusLog) error
}
