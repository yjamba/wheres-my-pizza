package services

import (
	"context"

	"wheres-my-pizza/internal/tracking/domain/models"
	"wheres-my-pizza/internal/tracking/domain/ports"
)

type WorkerService struct {
	workerRepo ports.WorkerRepository
}

func NewWorkerService(workerRepo ports.WorkerRepository) *WorkerService {
	return &WorkerService{
		workerRepo: workerRepo,
	}
}

func (s *WorkerService) GetWorkersStatuses(ctx context.Context) ([]models.Worker, error) {
	workers, err := s.workerRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	return workers, nil
}
