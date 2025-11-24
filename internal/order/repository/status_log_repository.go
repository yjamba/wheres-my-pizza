package repository

import (
	"context"
	"database/sql"
	"log/slog"
	"wheres-my-pizza/internal/order/domain/models"
	"wheres-my-pizza/internal/order/domain/ports"
	"wheres-my-pizza/internal/shared/postgres"
)

type StatusLogRepository struct {
	db     *postgres.DB
	logger *slog.Logger
}

func NewStatusLogRepository(db *postgres.DB, logger *slog.Logger) ports.StatusRepository {
	return &StatusLogRepository{
		db:     db,
		logger: logger,
	}
}

func (s *StatusLogRepository) Save(ctx context.Context, status *models.OrderStatusLog) error {
	tx, err := s.db.GetConn().BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	query := `
	INSERT INTO order_status_logs (created_at, order_id, status, changed_by, changed_at, notes) 
	VALUES ($1, $2, $3, $4, $5, $6)`

	_, err = tx.ExecContext(ctx, query,
		status.CreatedAt,
		status.OrderID,
		status.Status,
		status.ChangedBy,
		status.ChangeAt,
		status.Notes,
	)
	if err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

func (s *StatusLogRepository) SaveWithTx(ctx context.Context, tx *sql.Tx, status *models.OrderStatusLog) error {
	query := `
    INSERT INTO order_status_logs (order_id, status, changed_by, notes) 
    VALUES ($1, $2, $3, $4)`

	_, err := tx.ExecContext(ctx, query,
		status.CreatedAt,
		status.OrderID,
		status.Status,
		status.ChangedBy,
		status.ChangeAt,
		status.Notes,
	)
	return err
}
