package handlers

import (
	"net/http"

	"wheres-my-pizza/internal/order/handlers/middleware"
)

type RouteHandler struct {
	orderHandler *OrderHandler
	middleware   *middleware.MiddlewareChain
}

func NewRouteHandler(orderHandler *OrderHandler, middleware *middleware.MiddlewareChain) *RouteHandler {
	return &RouteHandler{
		orderHandler: orderHandler,
		middleware:   middleware,
	}
}

func (rh *RouteHandler) RegisterRoutes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /orders", rh.middleware.WrapHandler(rh.orderHandler.CreateOrder))

	return mux
}
