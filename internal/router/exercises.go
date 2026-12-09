package router

import "github.com/go-chi/chi/v5"

func (s *Server) exerciseRoutes() chi.Router {
	r := chi.NewRouter()

	r.Post("/{slug}/submit", s.exerciseHandler.Submit)

	return r
}
