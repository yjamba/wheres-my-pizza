package handlers

import (
	"net/http"
	"wheres-my-pizza/internal/notification/services"
)

type WorkerHandler struct {
	workerService services.WorkerService
}

func NewWorkerHandler(workerService services.WorkerService) *WorkerHandler {
	return &WorkerHandler{
		workerService: workerService,
	}
}

func (wh *WorkerHandler) GetStatus(w http.ResponseWriter, r *http.Request) {
	// Implementation for getting worker status
}
