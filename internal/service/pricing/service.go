package pricing

import (
	"errors"

	"kart-challenge/internal/domain"
	"kart-challenge/internal/repository"
)

var (
	ErrInvalidQuantity = errors.New("invalid quantity")
	ErrProductNotFound = errors.New("product not found")
)

type Totals struct {
	SubtotalCents int64
	DiscountCents int64
	TotalCents    int64
	Products      []domain.Product
}

type Service struct {
	repo repository.ProductRepository
}

func New(repo repository.ProductRepository) *Service {
	return &Service{repo: repo}
}

// Calculate validates the request and computes order totals without coupons.
func (s *Service) Calculate(req domain.OrderReq) (Totals, error) {
	var totals Totals

	if len(req.Items) == 0 {
		return totals, ErrInvalidQuantity
	}

	// We will preserve product order as they appear in the request, but
	// ensure uniqueness in the returned product list.
	seen := make(map[string]bool)
	for _, item := range req.Items {
		if item.Quantity <= 0 {
			return Totals{}, ErrInvalidQuantity
		}
		p, ok := s.repo.GetByID(item.ProductID)
		if !ok {
			return Totals{}, ErrProductNotFound
		}
		line := p.PriceCents * int64(item.Quantity)
		totals.SubtotalCents += line
		if !seen[p.ID] {
			totals.Products = append(totals.Products, p)
			seen[p.ID] = true
		}
	}

	// No coupons yet; discount is zero
	totals.DiscountCents = 0
	totals.TotalCents = totals.SubtotalCents - totals.DiscountCents
	if totals.TotalCents < 0 {
		totals.TotalCents = 0
	}
	return totals, nil
}
