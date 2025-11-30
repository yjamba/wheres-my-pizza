package handlers

import "net/http"

<<<<<<< HEAD
type server struct {
=======
type Server struct {
>>>>>>> 6e38d65d2203d5ae31c5bf075717ba70f5b57718
	routeHandler *RouteHandler
	port         string
}

<<<<<<< HEAD
func NewServer(routeHandler *RouteHandler, port string) *server {
	return &server{
=======
func NewServer(routeHandler *RouteHandler, port string) *Server {
	return &Server{
>>>>>>> 6e38d65d2203d5ae31c5bf075717ba70f5b57718
		routeHandler: routeHandler,
		port:         port,
	}
}

<<<<<<< HEAD
func (s *server) StartServer() error {
=======
func (s *Server) StartServer() error {
>>>>>>> 6e38d65d2203d5ae31c5bf075717ba70f5b57718
	handler := s.routeHandler.RegisterRoutes()
	server := http.Server{
		Addr:    ":" + s.port,
		Handler: handler,
	}

	return server.ListenAndServe()
}
