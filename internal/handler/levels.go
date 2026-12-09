package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/RubFV/kairo/internal/htmx"
	"github.com/RubFV/kairo/internal/models"
	"github.com/RubFV/kairo/internal/service"
	"github.com/RubFV/kairo/internal/store"
	"github.com/RubFV/kairo/internal/tmpls"
	"github.com/go-chi/chi/v5"
)

type LevelService interface {
	ListGroupedByUnit(ctx context.Context, userID int64) ([]service.UnitGroup, error)
	GetLevelWithProgress(ctx context.Context, userID int64, slug string) (*models.LevelWithProgress, error)
}

type LevelHandler struct {
	svc       LevelService
	templates tmpls.Cache
	logger    *slog.Logger
}

func NewLevelHandler(svc LevelService, tmpl tmpls.Cache, logger *slog.Logger) *LevelHandler {
	return &LevelHandler{
		svc:       svc,
		templates: tmpl,
		logger:    logger,
	}
}

// List renderiza las 3 unidades con sus niveles, marcando cuáles están pendientes y cuáles completados.
func (h *LevelHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(UserIDContextKey).(int64)
	if !ok {
		htmx.Redirect(w, r, "/login")
		return
	}

	units, err := h.svc.ListGroupedByUnit(r.Context(), userID)
	if err != nil {
		h.logger.Error("error al listar unidades y niveles", "error", err, "user_id", userID)
		http.Error(w, "Error al cargar los niveles", http.StatusInternalServerError)
		return
	}

	data := map[string]any{
		"Units": units,
	}

	if err := h.templates.Render(w, r, "levels_list.html", data); err != nil {
		h.logger.Error("error al renderizar levels_list.html", "error", err)
		http.Error(w, "Error al mostrar la página", http.StatusInternalServerError)
	}
}

// Show renderiza el template del nivel (teoría, fórmulas, ejemplo resuelto y ejercicios).
func (h *LevelHandler) Show(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(UserIDContextKey).(int64)
	if !ok {
		htmx.Redirect(w, r, "/login")
		return
	}

	slug := chi.URLParam(r, "slug")
	levelData, err := h.svc.GetLevelWithProgress(r.Context(), userID, slug)
	if err != nil {
		if errors.Is(err, store.ErrLevelNotFound) {
			http.Error(w, "Nivel no encontrado", http.StatusNotFound)
			return
		}
		h.logger.Error("error al obtener nivel", "error", err, "slug", slug, "user_id", userID)
		http.Error(w, "Error interno del servidor", http.StatusInternalServerError)
		return
	}

	templateName := "levels/" + levelData.Slug + ".html"
	if err := h.templates.Render(w, r, templateName, levelData); err != nil {
		h.logger.Error("error al renderizar nivel", "error", err, "template", templateName)
		http.Error(w, "Contenido del nivel no disponible", http.StatusInternalServerError)
	}
}
