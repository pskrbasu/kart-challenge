package repository

import "kart-challenge/internal/domain"

type ProductRepository interface {
	ListProducts() []domain.Product
	GetByID(id string) (domain.Product, bool)
}
