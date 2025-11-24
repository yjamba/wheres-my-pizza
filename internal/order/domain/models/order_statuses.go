package models

import "time"

const (
	MaxTableNumber = 100
)

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "received"
	OrderStatusConfirmed OrderStatus = "cooking"
	OrderStatusPreparing OrderStatus = "ready"
	OrderStatusDelivered OrderStatus = "completed"
	OrderStatusCancelled OrderStatus = "cancelled"
)

type OrderType string

const (
	OrderTypeDineIn   OrderType = "dine-in"
	OrderTypeTakeout  OrderType = "takeout"
	OrderTypeDelivery OrderType = "delivery"
)

type OrderStatusLog struct {
	ID int

	CreatedAt time.Time
	OrderID   string
	Status    OrderStatus

	ChangedBy string
	ChangeAt  time.Time
	Notes     string
}
