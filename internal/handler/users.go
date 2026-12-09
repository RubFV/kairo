package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/RubFV/kairo/internal/auth"
	"github.com/RubFV/kairo/internal/htmx"
	"github.com/RubFV/kairo/internal/models"
	"github.com/RubFV/kairo/internal/service"
	"github.com/RubFV/kairo/internal/store"
	"github.com/RubFV/kairo/internal/tmpls"
	"github.com/gorilla/sessions"
)

type contextKey string

const UserIDContextKey contextKey = "user_id"

type UserService interface {
	Register(ctx context.Context, input models.RegisterInput) (*models.User, error)
	Authenticate(ctx context.Context, email, password string) (*models.User, error)
	GetByID(ctx context.Context, id int64) (*models.User, error)
}

type UserHandler struct {
	svc      UserService
	sessions sessions.Store
	template tmpls.Cache
	logger   *slog.Logger
}

func NewUserHandler(svc UserService, sess sessions.Store, tmpl tmpls.Cache, logger *slog.Logger) *UserHandler {
	return &UserHandler{
		svc:      svc,
		sessions: sess,
		template: tmpl,
		logger:   logger,
	}
}

// NewCookieStore inicializa el store de gorilla/sessions con opciones seguras.

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Formulario inválido", http.StatusBadRequest)
		return
	}

	input := models.RegisterInput{
		Username: r.FormValue("username"),
		Email:    r.FormValue("email"),
		Password: r.FormValue("password"),
	}

	user, err := h.svc.Register(r.Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			http.Error(w, "Revisa tus datos (la contraseña requiere al menos 8 caracteres)", http.StatusUnprocessableEntity)
		case errors.Is(err, store.ErrDuplicateEmail):
			http.Error(w, "Ese correo ya está registrado", http.StatusConflict)
		case errors.Is(err, store.ErrDuplicateUsername):
			http.Error(w, "Ese nombre de usuario ya está en uso", http.StatusConflict)
		default:
			h.logger.Error("error al registrar usuario", "error", err)
			http.Error(w, "Error interno del servidor", http.StatusInternalServerError)
		}
		return
	}

	if err := h.saveUserSession(w, r, user.ID); err != nil {
		h.logger.Error("error al guardar sesión tras registro", "error", err, "user_id", user.ID)
		http.Error(w, "Error al iniciar sesión", http.StatusInternalServerError)
		return
	}

	htmx.Redirect(w, r, "/niveles")
}

func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Formulario inválido", http.StatusBadRequest)
		return
	}

	email := r.FormValue("email")
	password := r.FormValue("password")

	user, err := h.svc.Authenticate(r.Context(), email, password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			http.Error(w, "Correo o contraseña incorrectos", http.StatusUnauthorized)
			return
		}
		h.logger.Error("error al autenticar usuario", "error", err)
		http.Error(w, "Error interno del servidor", http.StatusInternalServerError)
		return
	}

	if err := h.saveUserSession(w, r, user.ID); err != nil {
		h.logger.Error("error al guardar sesión en login", "error", err, "user_id", user.ID)
		http.Error(w, "Error al iniciar sesión", http.StatusInternalServerError)
		return
	}

	htmx.Redirect(w, r, "/niveles")
}

func (h *UserHandler) Logout(w http.ResponseWriter, r *http.Request) {
	sess, err := h.sessions.Get(r, auth.SessionNameKey)
	if err == nil && sess != nil {
		sess.Values[auth.UserIDKey] = nil
		sess.Options.MaxAge = -1 // Expira la cookie inmediatamente
		if saveErr := sess.Save(r, w); saveErr != nil {
			h.logger.Error("error al cerrar sesión", "error", saveErr)
		}
	}

	htmx.Redirect(w, r, "/login")
}

// RequireAuth protege rutas verificando la sesión y pasando el user_id en el context.
func (h *UserHandler) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sess, err := h.sessions.Get(r, auth.SessionNameKey)
		if err != nil || sess == nil {
			htmx.Redirect(w, r, "/login")
			return
		}

		userID, ok := sess.Values[auth.UserIDKey].(int64)
		if !ok || userID <= 0 {
			htmx.Redirect(w, r, "/login")
			return
		}

		ctx := context.WithValue(r.Context(), UserIDContextKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (h *UserHandler) saveUserSession(w http.ResponseWriter, r *http.Request, userID int64) error {
	sess, _ := h.sessions.Get(r, auth.SessionNameKey)
	sess.Values[auth.UserIDKey] = userID
	return sess.Save(r, w)
}

func (h *UserHandler) LoginForm(w http.ResponseWriter, r *http.Request) {
	h.template.Render(w, r, "auth/login.html", nil)
}

func (h *UserHandler) RegisterForm(w http.ResponseWriter, r *http.Request) {
	h.template.Render(w, r, "auth/register.html", nil)
}
