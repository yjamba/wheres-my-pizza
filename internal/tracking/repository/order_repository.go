package repository

import (
	"context"
	"database/sql"
	"errors"

	"wheres-my-pizza/internal/shared/postgres"
	"wheres-my-pizza/internal/tracking/domain/models"
	"wheres-my-pizza/internal/tracking/domain/ports"
)

type OrderRepository struct {
	db *postgres.DB
}

func NewOrderRepository(db *postgres.DB) ports.OrderRepository {
	return &OrderRepository{
		db: db,
	}
}

func (o *OrderRepository) Get(ctx context.Context, orderNumber string) (models.Order, error) {
	tx, err := o.db.GetConn().BeginTx(ctx, nil)
	if err != nil {
		return models.Order{}, err
	}

	query := `
	SELECT 
		number, 
		status, 
		updated_at, 
		processed_by 
	FROM orders 
	WHERE number = $1`

	var order models.Order
	err = tx.QueryRowContext(ctx, query, orderNumber).Scan(
		&order.OrderNumber,
		&order.CurrentStatus,
		&order.UpdatedAt,
		&order.ProcessedBy,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Order{}, models.ErrOrderNotFound
		}

		return models.Order{}, err
	}

	return order, nil
}
