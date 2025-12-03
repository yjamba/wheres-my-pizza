package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"unicode"

	"wheres-my-pizza/internal/order/domain/models"
	"wheres-my-pizza/internal/order/domain/ports"
	"wheres-my-pizza/internal/shared/broker/messages"
)

var (
	ErrInvalidCustomerName       = errors.New("invalid customer name")
	ErrInvalidOrderType          = errors.New("invalid order type")
	ErrInvalidLengthOfOrderItems = errors.New("invalid length of order items")
	ErrInvalidDeliveryAddress    = errors.New("invalid delivery address")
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
		s.logger.Error("", slog.String("action", ErrInvalidCustomerName.Error()))
		return "", ErrInvalidCustomerName
	}

	for _, letter := range order.CustomerName {
		if letter != ' ' && !unicode.IsLetter(letter) {
			s.logger.Error("", slog.String("action", ErrInvalidCustomerName.Error()))
			return "", ErrInvalidCustomerName
		}
	}

	if order.Type != models.OrderTypeDineIn &&
		order.Type != models.OrderTypeTakeout &&
		order.Type != models.OrderTypeDelivery {
		s.logger.Error("", slog.String("action", "validation_failed"))
		return "", ErrInvalidOrderType
	}

	if len(order.OrderItems) == 0 || len(order.OrderItems) > 20 {
		s.logger.Error("", slog.String("action", "validation_failed"))
		return "", ErrInvalidLengthOfOrderItems
	}

	for _, item := range order.OrderItems {
		if len(item.Name) < 1 || len(item.Name) > 50 {
			s.logError("validation_failed", fmt.Errorf("invalid name for order item: %s", item.Name))
			return "", fmt.Errorf("invalid name for order item: %s", item.Name)
		}

		if item.Quantity <= 0 || item.Quantity > 10 {
			s.logError("validation_failed", fmt.Errorf("invalid quantity for order item: %s", item.Name))
			return "", fmt.Errorf("invalid quantity for order item: %s", item.Name)
		}

		if item.Price < 0.01 || item.Price > 999.99 {
			s.logError("validation_failed", fmt.Errorf("invalid price for order item: %s", item.Name))
			return "", fmt.Errorf("invalid price for order item: %s", item.Name)
		}
	}

	if order.Type == models.OrderTypeDelivery {
		if order.TableNumber != 0 {
			err := errors.New("table number must be zero for delivery orders")
			s.logError("action", err)
			return "", err
		}

		if order.DeliveryAddress == "" {
			s.logError("validation_failed", ErrInvalidDeliveryAddress)
			return "", ErrInvalidDeliveryAddress
		}

		if len(order.DeliveryAddress) < 10 {
			s.logError("validation_failed", ErrInvalidDeliveryAddress)
			return "", ErrInvalidDeliveryAddress
		}
	}

	if order.Type == models.OrderTypeDineIn {
		if order.DeliveryAddress != "" {
			err := errors.New("delivery address must be empty for dine-in orders")
			s.logError("validation_failed", err)
			return "", err
		}

		if order.TableNumber <= 0 || order.TableNumber > 100 {
			err := fmt.Errorf("invalid table number: %d", order.TableNumber)
			s.logError("validation_failed", err)
			return "", err
		}

		isAvailable, err := s.orderRepo.CheckIsTableAvailable(ctx, order.TableNumber)
		if err != nil {
			s.logError("db_transaction_failed", err)
			return "", err
		}

		if !isAvailable {
			err := fmt.Errorf("table %d is not available", order.TableNumber)
			s.logError("table_not_available", err)
			return "", err
		}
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
	order.ProcessedBy = "order-service"

	orderNumber, err := s.orderRepo.Save(ctx, order)
	if err != nil {
		s.logError("db_transaction_failed", err)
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
		s.logError("rabbitmq_publish_failed", err)

		slog.Error("", "error", err.Error())

		return "", err
	}

	s.logger.Debug("", slog.String("action", "order_published"), slog.String("message", "order published to the broker"))
	s.logger.Debug("", slog.String("action", "order_received"), slog.String("message", "order published to kitchen"))

	return orderNumber, nil
}

func (s *OrderService) logError(action string, err error) {
	s.logger.Error(
		"",
		slog.String("action", action),
		slog.String("message", err.Error()),
	)
}
