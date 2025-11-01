package domain

// Product represents an item that can be ordered.
// Prices are represented in whole cents to avoid floating-point rounding errors.
type Product struct {
	ID         string
	Name       string
	PriceCents int64
	Category   string
	Image      ProductImage
}

type ProductImage struct {
	Thumbnail string
	Mobile    string
	Tablet    string
	Desktop   string
}

// OrderItem represents a product and its quantity in an order request.
type OrderItem struct {
	ProductID string
	Quantity  int
}

// Order represents a placed order including computed totals.
type Order struct {
	ID            string
	Items         []OrderItem
	Products      []Product
	SubtotalCents int64
	DiscountCents int64
	TotalCents    int64
}

// OrderReq is the domain representation of a place order request.
type OrderReq struct {
	CouponCode string
	Items      []OrderItem
}
