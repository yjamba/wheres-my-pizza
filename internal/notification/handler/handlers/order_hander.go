package handlers

import (
	"encoding/json"
	"net/http"
	"wheres-my-pizza/internal/notification/domain/ports"
)

const (
	OrderPathValue = "order_number"
)

type OrderHandler struct {
	orderRepo ports.OrderRepository
}

func NewOrderHandler(orderRepo ports.OrderRepository) *OrderHandler {
	return &OrderHandler{
		orderRepo: orderRepo,
	}
}

func (h *OrderHandler) GetStatus(w http.ResponseWriter, r *http.Request) {
	orderNumber := r.PathValue(OrderPathValue)

	if orderNumber == "" {
		http.Error(w, "order_number is required", http.StatusBadRequest)
		return
	}

	order, err := h.orderRepo.Get(r.Context(), orderNumber)
	if err != nil {
		http.Error(w, "failed to get order", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(order)
	if err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (h *OrderHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	// Implementation for getting order history goes here
}
