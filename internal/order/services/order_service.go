package services

import (
	"context"
	"errors"
	"log/slog"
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
	publisher ports.Publisher
	logger    *slog.Logger
}

func NewOrderService(orderRepo ports.OrderRepository, publisher ports.Publisher, logger *slog.Logger) *OrderService {
	return &OrderService{
		orderRepo: orderRepo,
		publisher: publisher,
		logger:    logger,
	}
}

func (s *OrderService) GetOrderByID(ctx context.Context, id string) (*models.Order, error) {
	return s.orderRepo.GetByID(ctx, id)
}

func (s *OrderService) CreateOrder(ctx context.Context, order *models.Order) (string, error) {
	if len(order.CustomerName) < 1 || len(order.CustomerName) > 100 {
		return "", ErrInvalidCustomerName
	}

	if order.Type != models.OrderTypeDineIn &&
		order.Type != models.OrderTypeTakeout &&
		order.Type != models.OrderTypeDelivery {
		return "", ErrInvalidOrderType
	}

	if len(order.OrderItems) == 0 || len(order.OrderItems) > 20 {
		return "", ErrInvalidLengthOfOrderItems
	}

	for _, item := range order.OrderItems {
		if len(item.Name) < 1 || len(item.Name) > 50 {
			return "", errors.New("invalid name for order item: " + item.Name)
		}

		if item.Quantity <= 0 || item.Quantity > 10 {
			return "", errors.New("invalid quantity for order item: " + item.Name)
		}

		if item.Price < 0.01 || item.Price > 999.99 {
			return "", errors.New("invalid price for order item: " + item.Name)
		}
	}

	totalAmount := 0.0
	for _, item := range order.OrderItems {
		totalAmount += item.Price * float64(item.Quantity)
	}

	order.Status = models.OrderStatusPending
	order.TotalAmount = totalAmount

	orderNumber, err := s.orderRepo.Save(ctx, order)
	if err != nil {
		return "", err
	}

	// if err := s.publisher.Publish(ctx, "Orders", []byte(orderNumber)); err != nil {
	// 	return "", err
	// }

	return orderNumber, nil
}
