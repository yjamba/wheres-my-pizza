package handlers

import "net/http"

type Server struct {
	routeHandler *RouteHandler
	port         string
}

func NewServer(routeHandler *RouteHandler, port string) *Server {
	return &Server{
		routeHandler: routeHandler,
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
