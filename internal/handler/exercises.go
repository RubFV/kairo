package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/RubFV/kairo/internal/htmx"
	"github.com/RubFV/kairo/internal/service"
	"github.com/RubFV/kairo/internal/store"
	"github.com/RubFV/kairo/internal/tmpls"
	"github.com/go-chi/chi/v5"
)

type ExerciseService interface {
	SubmitAnswer(ctx context.Context, input service.SubmitAnswerInput) (*service.SubmissionResult, error)
}

type ExerciseHandler struct {
	svc       ExerciseService
	templates tmpls.Cache
	logger    *slog.Logger
}

func NewExerciseHandler(svc ExerciseService, tmpl tmpls.Cache, logger *slog.Logger) *ExerciseHandler {
	return &ExerciseHandler{
		svc:       svc,
		templates: tmpl,
		logger:    logger,
	}
}

// Submit procesa la respuesta de un ejercicio y devuelve el fragmento HTML (ideal para HTMX)
// con retroalimentación (pista si falló, procedimiento si acertó) y el resumen si completó el nivel.
func (h *ExerciseHandler) Submit(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(UserIDContextKey).(int64)
	if !ok {
		htmx.Redirect(w, r, "/login")
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Formulario inválido", http.StatusBadRequest)
		return
	}

	slug := chi.URLParam(r, "slug")
	result, err := h.svc.SubmitAnswer(r.Context(), service.SubmitAnswerInput{
		UserID: userID,
		Slug:   slug,
		Answer: r.FormValue("answer"),
		Unit:   r.FormValue("unit"),
	})
	if err != nil {
		if errors.Is(err, store.ErrExerciseNotFound) {
			http.Error(w, "Ejercicio no encontrado", http.StatusNotFound)
			return
		}
		h.logger.Error("error al evaluar ejercicio", "error", err, "slug", slug, "user_id", userID)
		http.Error(w, "Error al evaluar la respuesta", http.StatusInternalServerError)
		return
	}

	if err := h.templates.Render(w, r, "partials/exercise_feedback.html", result); err != nil {
		h.logger.Error("error al renderizar exercise_feedback.html", "error", err)
		http.Error(w, "Error al mostrar la retroalimentación", http.StatusInternalServerError)
	}
}
