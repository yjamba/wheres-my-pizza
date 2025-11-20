package handlers

import "net/http"

type RouteHandler struct {
	orderHandler *OrderHandler
}

func NewRouteHandler(orderHandler *OrderHandler) *RouteHandler {
	return &RouteHandler{
		orderHandler: orderHandler,
	}
}

func (rh *RouteHandler) RegisterRoutes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /orders", rh.orderHandler.CreateOrder)

	return mux
}
