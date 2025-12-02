package repository

import (
	"context"
	"database/sql"
	"errors"

	"wheres-my-pizza/internal/shared/postgres"
	"wheres-my-pizza/internal/tracking/domain/models"
	"wheres-my-pizza/internal/tracking/domain/ports"
)

type OrderStatusRepository struct {
	db *postgres.DB
}

func NewOrderStatusRepository(db *postgres.DB) ports.StatusLogRepository {
	return &OrderStatusRepository{
		db: db,
	}
}

func (o *OrderStatusRepository) Get(ctx context.Context, orderNumber string) ([]models.OrderHistory, error) {
	query := `
    SELECT 
		order_status_log.status, 
		order_status_log.changed_by, 
		order_status_log.changed_at 
    FROM order_status_log 
    JOIN orders ON order_status_log.order_id = orders.id
    WHERE orders.number = $1
    ORDER BY order_status_log.changed_at DESC
    `

	var logs []models.OrderHistory
	rows, err := o.db.GetConn().QueryContext(ctx, query, orderNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, models.ErrOrderNotFound
		}

		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var log models.OrderHistory
		err := rows.Scan(
			&log.Status,
			&log.ChangedBy,
			&log.Timestamp,
		)
		if err != nil {
			return nil, err
		}

		logs = append(logs, log)
	}

	if err = rows.Err(); err != nil {
		return logs, err
	}

	return logs, nil
}
