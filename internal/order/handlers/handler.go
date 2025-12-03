package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"wheres-my-pizza/internal/order/domain/models"
	"wheres-my-pizza/internal/order/handlers/dto"
	"wheres-my-pizza/internal/order/repository"
	"wheres-my-pizza/internal/order/services"
)

type OrderHandler struct {
	service *services.OrderService
}

func NewOrderHandler(service *services.OrderService) *OrderHandler {
	return &OrderHandler{
		service: service,
	}
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var order *models.Order
	var orderRequest dto.OrderRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&orderRequest); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	order = &models.Order{
		CustomerName:    orderRequest.CustomerName,
		Type:            models.OrderType(orderRequest.OrderType),
		DeliveryAddress: orderRequest.DeliveryAddress,
		TableNumber:     orderRequest.TableNumber,
	}

	for _, itemReq := range orderRequest.OrderItems {
		order.OrderItems = append(order.OrderItems, &models.OrderItem{
			Name:     itemReq.Name,
			Quantity: itemReq.Quantity,
			Price:    itemReq.Price,
		})
	}

	id, err := h.service.CreateOrder(r.Context(), order)
	if err != nil {
		if errors.Is(err, repository.ErrDBNoConnection) {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	order, err = h.service.GetOrderByID(r.Context(), id)
	if err != nil {
		http.Error(w, "Order not found after creation", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(dto.OrderResponse{
		OrderNumber: order.Number,
		Status:      string(order.Status),
		TotalAmount: order.TotalAmount,
	})
}
