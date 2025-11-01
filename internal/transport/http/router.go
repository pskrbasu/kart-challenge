package httptransport

import (
	"encoding/json"
	"kart-challenge/internal/repository"
	"kart-challenge/internal/service/pricing"
	"log/slog"
	"net/http"
)

func NewMux(logger *slog.Logger, products repository.ProductRepository, price *pricing.Service, apiKey string) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// Products
	mux.Handle("/product", listProductsHandler(logger, products))
	mux.Handle("/product/", getProductHandler(logger, products))

	// Order (secured)
	mux.Handle("/order", RequireAPIKey(apiKey, logger)(orderHandler(logger, price)))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		logger.Info("not_found", "method", r.Method, "path", r.URL.Path)
		http.NotFound(w, r)
	})

	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
