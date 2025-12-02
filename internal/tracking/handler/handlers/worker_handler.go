package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"wheres-my-pizza/internal/tracking/domain/models"
	"wheres-my-pizza/internal/tracking/services"
)

type WorkerHandler struct {
	workerService *services.WorkerService
	logger        *slog.Logger
}

func NewWorkerHandler(
	workerService *services.WorkerService,
	logger *slog.Logger,
) *WorkerHandler {
	return &WorkerHandler{
		workerService: workerService,
		logger:        logger,
	}
}

func (h *WorkerHandler) GetStatus(w http.ResponseWriter, r *http.Request) {
	h.logger.Debug("", slog.String("action", "request_received"), slog.String("message", "Request received"))
	workers, err := h.workerService.GetWorkersStatuses(r.Context())
	if err != nil {
		h.logger.Error("", slog.String("action", "db_query_failed"), slog.String("error", err.Error()))
		if errors.Is(err, models.ErrWorkerNotFound) {
			http.Error(w, "workers not found", http.StatusNotFound)
			return
		}
		http.Error(w, "failed to get workers statuses", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(workers)
	if err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}
