package api

import "kart-challenge/internal/domain"

func centsToFloat(cents int64) float64 {
	return float64(cents) / 100.0
}

func ToProductDTO(p domain.Product) ProductDTO {
	return ProductDTO{
		ID:       p.ID,
		Name:     p.Name,
		Price:    centsToFloat(p.PriceCents),
		Category: p.Category,
		Image: ProductImage{
			Thumbnail: p.Image.Thumbnail,
			Mobile:    p.Image.Mobile,
			Tablet:    p.Image.Tablet,
			Desktop:   p.Image.Desktop,
		},
	}
}

func ToOrderDTO(o domain.Order) OrderDTO {
	items := make([]OrderItemDTO, 0, len(o.Items))
	for _, it := range o.Items {
		items = append(items, OrderItemDTO{ProductID: it.ProductID, Quantity: it.Quantity})
	}
	products := make([]ProductDTO, 0, len(o.Products))
	for _, p := range o.Products {
		products = append(products, ToProductDTO(p))
	}
	return OrderDTO{
		ID:        o.ID,
		Total:     centsToFloat(o.TotalCents),
		Discounts: centsToFloat(o.DiscountCents),
		Items:     items,
		Products:  products,
	}
}

func FromOrderReqDTO(req OrderReqDTO) domain.OrderReq {
	items := make([]domain.OrderItem, 0, len(req.Items))
	for _, it := range req.Items {
		items = append(items, domain.OrderItem{ProductID: it.ProductID, Quantity: it.Quantity})
	}
	return domain.OrderReq{
		CouponCode: req.CouponCode,
		Items:      items,
	}
}
