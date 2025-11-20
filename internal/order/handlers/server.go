package handlers

import "net/http"

type server struct {
	routeHandler *RouteHandler
	port         string
}

func NewServer(routeHandler *RouteHandler, port string) *server {
	return &server{
		routeHandler: routeHandler,
		port:         port,
	}
}

func (s *server) StartServer() error {
	handler := s.routeHandler.RegisterRoutes()
	server := http.Server{
		Addr:    ":" + s.port,
		Handler: handler,
	}

	return server.ListenAndServe()
}
