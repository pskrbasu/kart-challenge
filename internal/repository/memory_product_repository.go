package repository

import (
	"sync"

	"kart-challenge/internal/domain"
)

type InMemoryProductRepository struct {
	mu    sync.RWMutex
	byID  map[string]domain.Product
	order []string
}

func NewInMemoryProductRepository(products []domain.Product) *InMemoryProductRepository {
	byID := make(map[string]domain.Product, len(products))
	order := make([]string, 0, len(products))
	for _, p := range products {
		byID[p.ID] = p
		order = append(order, p.ID)
	}
	return &InMemoryProductRepository{byID: byID, order: order}
}

func (r *InMemoryProductRepository) ListProducts() []domain.Product {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]domain.Product, 0, len(r.order))
	for _, id := range r.order {
		out = append(out, r.byID[id])
	}
	return out
}

func (r *InMemoryProductRepository) GetByID(id string) (domain.Product, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.byID[id]
	return p, ok
}
