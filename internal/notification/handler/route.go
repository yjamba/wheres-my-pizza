package handler

import (
	"net/http"
	"wheres-my-pizza/internal/notification/handler/handlers"
)

type RouteHandler struct {
	orderHandler  *handlers.OrderHandler
	workerHandler *handlers.WorkerHandler
}

func NewRouteHandler(orderHandler *handlers.OrderHandler, workerHandler *handlers.WorkerHandler) *RouteHandler {
	return &RouteHandler{
		orderHandler:  orderHandler,
		workerHandler: workerHandler,
	}
}

func (rh *RouteHandler) RegisterRoutes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /orders/{order_number}/status", rh.orderHandler.GetStatus)
	mux.HandleFunc("GET /orders/{order_number}/history", rh.orderHandler.GetHistory)

	mux.HandleFunc("GET /workers/status", rh.workerHandler.GetStatus)

	return mux
}
