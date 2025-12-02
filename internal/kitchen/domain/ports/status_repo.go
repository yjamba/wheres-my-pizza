package ports

import (
	"context"
	"database/sql"

	"wheres-my-pizza/internal/kitchen/domain/models"
)

type StatusLogRepo interface {
	SaveWithTx(ctx context.Context, tx *sql.Tx, log *models.OrderStatusLog) error
}
