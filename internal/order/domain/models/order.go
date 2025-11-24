package models

import "time"

type Order struct {
	ID uint64

	CreatedAt time.Time
	UpdatedAt time.Time

	Number          string
	CustomerName    string
	Type            OrderType
	TableNumber     int
	DeliveryAddress string

	TotalAmount float64
	Priority    int
	Status      OrderStatus
	ProcessedBy string
	CompletedAt time.Time

	OrderItems []*OrderItem
}
