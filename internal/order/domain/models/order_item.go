package models

import "time"

type OrderItem struct {
	ID uint64

	CreatedAt time.Time
	OrderID   uint64

	Name     string
	Quantity int
	Price    float64
}
