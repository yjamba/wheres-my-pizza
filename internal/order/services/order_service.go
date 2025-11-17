package services

import (
	"context"
	"errors"
	"wheres-my-pizza/internal/order/domain/models"
	"wheres-my-pizza/internal/order/domain/ports"
)

var (
	ErrInvalidCustomerName       = errors.New("invalid customer name")
	ErrInvalidOrderType          = errors.New("invalid order type")
	ErrInvalidLengthOfOrderItems = errors.New("invalid length of order items")
)

type OrderService struct {
	orderRepo ports.OrderRepository
}

func NewOrderService(orderRepo ports.OrderRepository) *OrderService {
	return &OrderService{
		orderRepo: orderRepo,
	}
}

func (s *OrderService) GetOrderByID(ctx context.Context, id int) (*models.Order, error) {
	return s.orderRepo.GetByID(ctx, id)
}

func (s *OrderService) CreateOrder(ctx context.Context, order *models.Order) (int, error) {
	if len(order.CustomerName) < 1 || len(order.CustomerName) > 100 {
		return 0, ErrInvalidCustomerName
	}

	if order.Type != "dine-in" && order.Type != "takeaway" && order.Type != "delivery" {
		return 0, ErrInvalidOrderType
	}

	if len(order.OrderItems) == 0 || len(order.OrderItems) > 20 {
		return 0, ErrInvalidLengthOfOrderItems
	}

	return 0, nil
}
