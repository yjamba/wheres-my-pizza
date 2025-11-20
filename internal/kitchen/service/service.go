package service

import (
	"context"
	"wheres-my-pizza/internal/kitchen/repository"
)

type KitchenService interface {
	ProcessOrder(ctx context.Context, )
	GetCookingTime(ctx context.Context, )
}

type kitchenService struct {
	repo *repository.KitchenRepository
}

func NewKitchenService(repo *repository.KitchenRepository) *kitchenService {
	return &kitchenService{
		repo: repo,
	}
}

func (s *kitchenService) ProcessOrder(ctx context.Context) {

}

func (s *kitchenService) canHandlerOrderType(ctx context.Context) {

}

func (s *kitchenService) GetCookingTime(ctx context.Context) {

}
