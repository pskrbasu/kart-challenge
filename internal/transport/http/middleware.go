package httptransport

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

func RequireAPIKey(expectedKey string, logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			provided := r.Header.Get("api_key")
			if provided == "" || provided != expectedKey {
				logger.Warn("unauthorized_request", "path", r.URL.Path)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				_ = json.NewEncoder(w).Encode(map[string]string{
					"error":   "unauthorized",
					"message": "missing or invalid api_key",
				})
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
