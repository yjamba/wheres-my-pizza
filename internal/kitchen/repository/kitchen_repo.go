package repository

import (
	"context"
	"wheres-my-pizza/internal/kitchen/service"
)

type KitchenRepository interface {
}

type kitchenRepository struct {
	service service.KitchenService
}

func NewKitchenRepo(service *service.kitchenService) *kitchenRepository {
	return &kitchenRepository{service: service}
}

func (k *kitchenRepository)ProcessOrder(ctx context.Context) {

}

func (k *kitchenRepository)GetCookingTime(ctx context.Context) {

}
