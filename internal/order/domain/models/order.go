package models

import "time"

type Order struct {
	ID uint64

	CreatedAt time.Time
	UpdatedAt time.Time

	Number          string
	CustomerName    string
	Type            string
	TableNumber     int
	DeliveryAddress string

	TotalAmount float64
	Priority    int
	Status      string
	ProcessedBy string
	CompletedAt time.Time

	OrderItems []*OrderItem
}
