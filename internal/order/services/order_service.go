package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"wheres-my-pizza/internal/order/domain/models"
	"wheres-my-pizza/internal/order/domain/ports"
	"wheres-my-pizza/internal/shared/broker/messages"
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

	if order.Type == models.OrderTypeDelivery {
		if order.TableNumber != 0 {
			return "", errors.New("table number must be zero for delivery orders")
		}

		if order.DeliveryAddress == "" {
			return "", errors.New("delivery address is required for delivery orders")
		}

		if len(order.DeliveryAddress) < 10 {
			return "", errors.New("invalid delivery address")
		}
	}

	if order.Type == models.OrderTypeDineIn {
		if order.DeliveryAddress != "" {
			return "", errors.New("delivery address must be empty for dine-in orders")
		}

		tableNumber := s.orderRepo.GetAvailableTable(ctx)
		if tableNumber == -1 {
			return "", errors.New("no available tables")
		}

		order.TableNumber = tableNumber
	}

	totalAmount := 0.0
	for _, item := range order.OrderItems {
		item.CreatedAt = time.Now()
		totalAmount += item.Price * float64(item.Quantity)
	}

	if totalAmount > 100.0 {
		order.Priority = 10
	} else if totalAmount > 50.0 {
		order.Priority = 5
	} else {
		order.Priority = 1
	}

	order.CreatedAt = time.Now()
	order.UpdatedAt = time.Now()
	order.Status = models.OrderStatusPending
	order.TotalAmount = totalAmount
<<<<<<< HEAD
=======
	order.ProcessedBy = "order-service"
>>>>>>> 6e38d65d2203d5ae31c5bf075717ba70f5b57718

	orderNumber, err := s.orderRepo.Save(ctx, order)
	if err != nil {
		return "", err
	}

	key := fmt.Sprintf("kitchen.%s.%d", order.Type, order.Priority)

	message := messages.OrderMessage{
		OrderNumber:     orderNumber,
		CustomerName:    order.CustomerName,
		OrderType:       string(order.Type),
		TableNumber:     order.TableNumber,
		DeliveryAddress: order.DeliveryAddress,
		TotalAmount:     order.TotalAmount,
		Priority:        order.Priority,
	}

	for _, item := range order.OrderItems {
		message.Items = append(message.Items, messages.OrderItemMessage{
			Name:     item.Name,
			Quantity: item.Quantity,
			Price:    item.Price,
		})
	}

	data, err := json.Marshal(message)
	if err != nil {
		slog.Error("", "error", err.Error())
		return "", err
	}

	if err := s.publisher.Publish(messages.OrderExchange, key, data); err != nil {
		slog.Error("", "error", err.Error())
		return "", err
	}

	return orderNumber, nil
}
