package repository

import (
    "context"
    "database/sql"
    "fmt"
    "log/slog"

    "wheres-my-pizza/internal/kitchen/domain/models"
    "wheres-my-pizza/internal/kitchen/domain/ports"
    shared "wheres-my-pizza/internal/shared/postgres"
)

type StatusLogRepository struct {
    db     *shared.DB
    logger *slog.Logger
}

func NewStatusLogRepository(db *shared.DB, logger *slog.Logger) ports.StatusLogRepo {
    return &StatusLogRepository{
        db:     db,
        logger: logger,
    }
}

func (s *StatusLogRepository) SaveWithTx(ctx context.Context, tx *sql.Tx, log *models.OrderStatusLog) error {
    query := `
    INSERT INTO order_status_log (order_id, status, changed_by, notes)
    VALUES ($1, $2, $3, $4)`

    _, err := tx.ExecContext(ctx, query,
        log.OrderID,
        log.Status,
        log.ChangedBy,
        log.Notes,
    )
    if err != nil {
        return fmt.Errorf("failed to insert status log: %w", err)
    }

    return nil
}
