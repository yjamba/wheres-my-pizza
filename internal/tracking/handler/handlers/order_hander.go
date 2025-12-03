package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"wheres-my-pizza/internal/tracking/domain/models"
	"wheres-my-pizza/internal/tracking/domain/ports"
)

const (
	OrderPathValue = "order_number"
)

type OrderHandler struct {
	orderRepo       ports.OrderRepository
	orderStatusRepo ports.StatusLogRepository

	logger *slog.Logger
}

func NewOrderHandler(
	orderRepo ports.OrderRepository,
	orderStatusRepo ports.StatusLogRepository,
	logger *slog.Logger,
) *OrderHandler {
	return &OrderHandler{
		orderRepo:       orderRepo,
		orderStatusRepo: orderStatusRepo,
		logger:          logger,
	}
}

func (h *OrderHandler) GetStatus(w http.ResponseWriter, r *http.Request) {
	orderNumber := r.PathValue(OrderPathValue)

	h.logger.Debug("", slog.String("action", "request_received"), slog.String("message", "Request received"))

	if orderNumber == "" {
		http.Error(w, "order_number is required", http.StatusBadRequest)
		return
	}

	order, err := h.orderRepo.Get(r.Context(), orderNumber)
	if err != nil {
		h.logger.Error("", slog.String("action", "db_query_failed"), slog.String("error", err.Error()))
		if errors.Is(err, models.ErrOrderNotFound) {
			http.Error(w, "order not found", http.StatusNotFound)
			return
		}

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
	orderNumber := r.PathValue(OrderPathValue)

	h.logger.Debug("", slog.String("action", "request_received"), slog.String("message", "Request received"))

	if orderNumber == "" {
		http.Error(w, "order_number is required", http.StatusBadRequest)
		return
	}

	history, err := h.orderStatusRepo.Get(r.Context(), orderNumber)
	if err != nil {
		h.logger.Error("", slog.String("action", "db_query_failed"), slog.String("error", err.Error()))

		if errors.Is(err, models.ErrOrderNotFound) {
			http.Error(w, "order not found", http.StatusNotFound)
			return
		}

		http.Error(w, "failed to get order history", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(history)
	if err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}
