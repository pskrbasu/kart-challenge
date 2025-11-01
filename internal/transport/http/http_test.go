package httptransport

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"kart-challenge/internal/data"
	"kart-challenge/internal/logging"
	"kart-challenge/internal/repository"
	"kart-challenge/internal/service/pricing"
)

const testAPIKey = "apitest"

func setupMux() *http.ServeMux {
	logger := logging.New()
	repo := repository.NewInMemoryProductRepository(data.DefaultProducts())
	price := pricing.New(repo)
	return NewMux(logger, repo, price, testAPIKey)
}

func TestListProducts_OK(t *testing.T) {
	mux := setupMux()
	req := httptest.NewRequest(http.MethodGet, "/product", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	var arr []map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &arr); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if len(arr) == 0 {
		t.Fatalf("expected some products")
	}
}

func TestGetProduct_OK(t *testing.T) {
	mux := setupMux()
	req := httptest.NewRequest(http.MethodGet, "/product/10", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	var m map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &m); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if m["id"] != "10" {
		t.Fatalf("expected id 10, got %v", m["id"])
	}
}

func TestGetProduct_BadID(t *testing.T) {
	mux := setupMux()
	req := httptest.NewRequest(http.MethodGet, "/product/abc", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestGetProduct_NotFound(t *testing.T) {
	mux := setupMux()
	req := httptest.NewRequest(http.MethodGet, "/product/9999", nil)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rr.Code)
	}
}

func TestPostOrder_OK(t *testing.T) {
	mux := setupMux()
	body := []byte(`{"items":[{"productId":"10","quantity":2}]}`)
	req := httptest.NewRequest(http.MethodPost, "/order", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("api_key", testAPIKey)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	var m map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &m); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if m["total"] == nil || m["discounts"] == nil {
		t.Fatalf("missing totals in response")
	}
}

func TestPostOrder_Unauthorized(t *testing.T) {
	mux := setupMux()
	body := []byte(`{"items":[{"productId":"10","quantity":1}]}`)
	req := httptest.NewRequest(http.MethodPost, "/order", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rr.Code)
	}
}

func TestPostOrder_InvalidProduct(t *testing.T) {
	mux := setupMux()
	body := []byte(`{"items":[{"productId":"010","quantity":2}]}`)
	req := httptest.NewRequest(http.MethodPost, "/order", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("api_key", testAPIKey)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", rr.Code)
	}
}

func TestPostOrder_InvalidQuantity(t *testing.T) {
	mux := setupMux()
	body := []byte(`{"items":[{"productId":"10","quantity":0}]}`)
	req := httptest.NewRequest(http.MethodPost, "/order", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("api_key", testAPIKey)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", rr.Code)
	}
}

func TestPostOrder_BadJSON(t *testing.T) {
	mux := setupMux()
	body := []byte(`{"items": [}`)
	req := httptest.NewRequest(http.MethodPost, "/order", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("api_key", testAPIKey)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestOrder_MethodNotAllowed(t *testing.T) {
	mux := setupMux()
	req := httptest.NewRequest(http.MethodGet, "/order", nil)
	req.Header.Set("api_key", testAPIKey)
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rr.Code)
	}
}
