package router

import (
	"net/http"
	"time"

	"github.com/RubFV/kairo/internal/handler"
	"github.com/RubFV/kairo/ui"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Server struct {
	router          *chi.Mux
	userHandler     *handler.UserHandler
	levelHandler    *handler.LevelHandler
	exerciseHandler *handler.ExerciseHandler
}

func NewServer(
	userH *handler.UserHandler,
	levelH *handler.LevelHandler,
	exercisesH *handler.ExerciseHandler,
) *Server {
	return &Server{
		router:          chi.NewRouter(),
		userHandler:     userH,
		levelHandler:    levelH,
		exerciseHandler: exercisesH,
	}
}

func (s *Server) Setup() *chi.Mux {
	s.router.Use(middleware.Logger)
	s.router.Use(middleware.Recoverer)
	s.router.Use(middleware.Compress(5))
	s.router.Use(middleware.Timeout(60 * time.Second))

	// Archivos estáticos embebidos (CSS, JS, diagramas SVG/PNG de los circuitos)
	s.router.Handle("/static/*", http.FileServer(http.FS(ui.Embed)))

	// Rutas públicas de autenticación
	s.router.Get("/login", s.userHandler.LoginForm)
	s.router.Post("/login", s.userHandler.Login)
	s.router.Get("/register", s.userHandler.RegisterForm)
	s.router.Post("/register", s.userHandler.Register)
	s.router.Post("/logout", s.userHandler.Logout)

	// Rutas protegidas por sesión
	s.router.Group(func(r chi.Router) {
		r.Use(s.userHandler.RequireAuth)

		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/niveles", http.StatusSeeOther)
		})

		r.Mount("/niveles", s.levelRoutes())
		r.Mount("/ejercicios", s.exerciseRoutes())
	})

	return s.router
}
