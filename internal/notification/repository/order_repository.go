package repository

import (
	"context"
	"wheres-my-pizza/internal/notification/domain/models"
	"wheres-my-pizza/internal/notification/domain/ports"
	"wheres-my-pizza/internal/shared/postgres"
)

type OrderRepository struct {
	db postgres.DB
}

func NewOrderRepository(db postgres.DB) ports.OrderRepository {
	return &OrderRepository{
		db: db,
	}
}

func (o *OrderRepository) Get(ctx context.Context, orderNumber string) (models.Order, error) {
	tx, err := o.db.GetConn().BeginTx(ctx, nil)
	if err != nil {
		return models.Order{}, err
	}

	query := `SELECT order_number, status, updated_at, processed_by FROM orders WHERE order_number = $1`

	var order models.Order
	err = tx.QueryRowContext(ctx, query, orderNumber).Scan(
		&order.OrderNumber,
		&order.CurrentStatus,
		&order.UpdatedAt,
		&order.ProcessedBy,
	)
	if err != nil {
		return models.Order{}, err
	}

	return order, nil
}
