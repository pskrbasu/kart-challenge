package httptransport

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"kart-challenge/internal/api"
	"kart-challenge/internal/repository"
)

func listProductsHandler(logger *slog.Logger, repo repository.ProductRepository) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		products := repo.ListProducts()
		out := make([]api.ProductDTO, 0, len(products))
		for _, p := range products {
			out = append(out, api.ToProductDTO(p))
		}
		writeJSON(w, http.StatusOK, out)
	})
}

func getProductHandler(logger *slog.Logger, repo repository.ProductRepository) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		// Expect path: /product/{id}
		path := strings.TrimPrefix(r.URL.Path, "/product/")
		if path == "" || strings.Contains(path, "/") {
			http.NotFound(w, r)
			return
		}

		// Validate ID as integer per OpenAPI (but we store as string)
		if _, err := strconv.ParseInt(path, 10, 64); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		p, ok := repo.GetByID(path)
		if !ok {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, http.StatusOK, api.ToProductDTO(p))
	})
}
