package handler

import "net/http"

type Server struct {
	routeHandler *RouteHandler
	port         string
}

func NewServer(handler *RouteHandler, port string) *Server {
	return &Server{
		routeHandler: handler,
		port:         port,
	}
}

func (s *Server) StartServer() error {
	handler := s.routeHandler.RegisterRoutes()
	server := http.Server{
		Addr:    ":" + s.port,
		Handler: handler,
	}

	return server.ListenAndServe()
}
