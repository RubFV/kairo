package router

import "github.com/go-chi/chi/v5"

func (s *Server) levelRoutes() chi.Router {
	r := chi.NewRouter()

	r.Get("/", s.levelHandler.List)
	r.Get("/{slug}", s.levelHandler.Show)

	return r
}
