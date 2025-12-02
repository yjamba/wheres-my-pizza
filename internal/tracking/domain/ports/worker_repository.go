package ports

import (
	"context"

	"wheres-my-pizza/internal/tracking/domain/models"
)

type WorkerRepository interface {
	GetAll(ctx context.Context) ([]models.Worker, error)
}
