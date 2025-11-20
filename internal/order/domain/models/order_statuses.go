package models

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
