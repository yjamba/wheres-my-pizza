package repository

import (
	"context"
	"wheres-my-pizza/internal/kitchen/domain/ports"
	shared "wheres-my-pizza/internal/shared/postgres"
)

type kitchenRepository struct {
	db            *shared.DB
	statusLogRepo ports.StatusLogRepo
}

func NewKitchenRepo(db *shared.DB, statustLogRepo ports.StatusLogRepo) *kitchenRepository {
	return &kitchenRepository{db: db}
}

func (k *kitchenRepository) ProcessOrder(ctx context.Context) {

}

func (k *kitchenRepository) GetCookingTime(ctx context.Context) {

}
