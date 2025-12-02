package repository

import (
	"context"

	"wheres-my-pizza/internal/shared/postgres"
	"wheres-my-pizza/internal/tracking/domain/models"
	"wheres-my-pizza/internal/tracking/domain/ports"
)

type WorkerRepository struct {
	db *postgres.DB
}

func NewWorkerRepository(db *postgres.DB) ports.WorkerRepository {
	return &WorkerRepository{
		db: db,
	}
}

func (w *WorkerRepository) GetAll(ctx context.Context) ([]models.Worker, error) {
	query := `
	SELECT 
		name, 
		status, 
		orders_processed, 
		last_seen 
	FROM workers`

	rows, err := w.db.GetConn().QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var workers []models.Worker
	for rows.Next() {
		var worker models.Worker
		if err := rows.Scan(
			&worker.WorkerName,
			&worker.Status,
			&worker.OrdersProcessed,
			&worker.LastSeen); err != nil {
			return nil, err
		}
		workers = append(workers, worker)
	}

	return workers, nil
}
