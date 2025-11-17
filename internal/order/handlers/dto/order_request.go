package dto

type OrderRequest struct {
	CustomerName string             `json:"customer_name"`
	OrderType    string             `json:"order_type"`
	OrderItems   []OrderItemRequest `json:"order_items"`
}

type OrderItemRequest struct {
	Name     string  `json:"name"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
}
