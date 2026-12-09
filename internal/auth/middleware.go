package auth

import (
	"net/http"

	"github.com/RubFV/kairo/internal/htmx"
)

func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, err := SessionStore.Get(r, SessionNameKey)
		if err != nil {
			htmx.Redirect(w, r, "/login")
			return
		}

		authenticated, ok := session.Values[AuthKey].(bool)
		if !ok || !authenticated {
			htmx.Redirect(w, r, "/login")
			return
		}

		next.ServeHTTP(w, r)
	})
}
