package service

import (
	"context"
	"log/slog"
	"wheres-my-pizza/internal/kitchen/domain/ports"
)

type kitchenService struct {
	repo      ports.KitchenRepository
	consumer  ports.Consumer
	publisher ports.Publisher
	logger    *slog.Logger
}

func NewKitchenService(repo ports.KitchenRepository, consumer ports.Consumer, publisher ports.Publisher, logger *slog.Logger) *kitchenService {
	return &kitchenService{
		repo:      repo,
		consumer:  consumer,
		publisher: publisher,
		logger:    logger,
	}
}

func (s *kitchenService) ProcessOrder(ctx context.Context) {

}

func (s *kitchenService) canHandlerOrderType(ctx context.Context) {

}

func (s *kitchenService) GetCookingTime(ctx context.Context) {

}
