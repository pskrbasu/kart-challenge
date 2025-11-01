package api

// DTOs that mirror the OpenAPI schema for wire format.

type ProductDTO struct {
	ID       string       `json:"id"`
	Name     string       `json:"name"`
	Price    float64      `json:"price"`
	Category string       `json:"category"`
	Image    ProductImage `json:"image"`
}

type ProductImage struct {
	Thumbnail string `json:"thumbnail"`
	Mobile    string `json:"mobile"`
	Tablet    string `json:"tablet"`
	Desktop   string `json:"desktop"`
}

type OrderItemDTO struct {
	ProductID string `json:"productId"`
	Quantity  int    `json:"quantity"`
}

type OrderReqDTO struct {
	CouponCode string         `json:"couponCode,omitempty"`
	Items      []OrderItemDTO `json:"items"`
}

type OrderDTO struct {
	ID        string         `json:"id"`
	Total     float64        `json:"total"`
	Discounts float64        `json:"discounts"`
	Items     []OrderItemDTO `json:"items"`
	Products  []ProductDTO   `json:"products"`
}
