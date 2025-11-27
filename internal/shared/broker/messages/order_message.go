package messages

import "time"

type OrderMessage struct {
	OrderNumber     string             `json:"order_number"`
	CustomerName    string             `json:"customer_name"`
	OrderType       string             `json:"order_type"`
	TableNumber     int                `json:"table_number,omitempty"`
	DeliveryAddress string             `json:"delivery_address,omitempty"`
	Items           []OrderItemMessage `json:"items"`
	TotalAmount     float64            `json:"total_amount"`
	Priority        int                `json:"priority"`
}

type OrderItemMessage struct {
	Name     string  `json:"name"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
}

type KitchenUpdateMessage struct {
	OrderNumber string
	Status      string // прогресс
	ProcessedBy string // повар
	Completed   time.Time
}
