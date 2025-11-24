package dto

type OrderRequest struct {
	CustomerName    string             `json:"customer_name"`
	OrderType       string             `json:"order_type"`
	TableNumber     int                `json:"table_number,omitempty"`
	DeliveryAddress string             `json:"delivery_address,omitempty"`
	OrderItems      []OrderItemRequest `json:"items"`
}

type OrderItemRequest struct {
	Name     string  `json:"name"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
}
