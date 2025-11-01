package data

import "kart-challenge/internal/domain"

func DefaultProducts() []domain.Product {
	return []domain.Product{
		{
			ID:         "10",
			Name:       "Chicken Waffle",
			PriceCents: 1330,
			Category:   "Waffle",
			Image: domain.ProductImage{
				Thumbnail: "https://orderfoodonline.deno.dev/public/images/image-waffle-thumbnail.jpg",
				Mobile:    "https://orderfoodonline.deno.dev/public/images/image-waffle-mobile.jpg",
				Tablet:    "https://orderfoodonline.deno.dev/public/images/image-waffle-tablet.jpg",
				Desktop:   "https://orderfoodonline.deno.dev/public/images/image-waffle-desktop.jpg",
			},
		},
		{
			ID:         "11",
			Name:       "Berry Pancakes",
			PriceCents: 990,
			Category:   "Pancake",
			Image: domain.ProductImage{
				Thumbnail: "https://orderfoodonline.deno.dev/public/images/image-pancakes-thumbnail.jpg",
				Mobile:    "https://orderfoodonline.deno.dev/public/images/image-pancakes-mobile.jpg",
				Tablet:    "https://orderfoodonline.deno.dev/public/images/image-pancakes-tablet.jpg",
				Desktop:   "https://orderfoodonline.deno.dev/public/images/image-pancakes-desktop.jpg",
			},
		},
		{
			ID:         "12",
			Name:       "Classic Burger",
			PriceCents: 1450,
			Category:   "Burger",
			Image: domain.ProductImage{
				Thumbnail: "https://orderfoodonline.deno.dev/public/images/image-burger-thumbnail.jpg",
				Mobile:    "https://orderfoodonline.deno.dev/public/images/image-burger-mobile.jpg",
				Tablet:    "https://orderfoodonline.deno.dev/public/images/image-burger-tablet.jpg",
				Desktop:   "https://orderfoodonline.deno.dev/public/images/image-burger-desktop.jpg",
			},
		},
		{
			ID:         "13",
			Name:       "Caesar Salad",
			PriceCents: 870,
			Category:   "Salad",
			Image: domain.ProductImage{
				Thumbnail: "https://orderfoodonline.deno.dev/public/images/image-salad-thumbnail.jpg",
				Mobile:    "https://orderfoodonline.deno.dev/public/images/image-salad-mobile.jpg",
				Tablet:    "https://orderfoodonline.deno.dev/public/images/image-salad-tablet.jpg",
				Desktop:   "https://orderfoodonline.deno.dev/public/images/image-salad-desktop.jpg",
			},
		},
		{
			ID:         "14",
			Name:       "Chocolate Cake",
			PriceCents: 650,
			Category:   "Dessert",
			Image: domain.ProductImage{
				Thumbnail: "https://orderfoodonline.deno.dev/public/images/image-cake-thumbnail.jpg",
				Mobile:    "https://orderfoodonline.deno.dev/public/images/image-cake-mobile.jpg",
				Tablet:    "https://orderfoodonline.deno.dev/public/images/image-cake-tablet.jpg",
				Desktop:   "https://orderfoodonline.deno.dev/public/images/image-cake-desktop.jpg",
			},
		},
		{
			ID:         "15",
			Name:       "Iced Coffee",
			PriceCents: 420,
			Category:   "Beverage",
			Image: domain.ProductImage{
				Thumbnail: "https://orderfoodonline.deno.dev/public/images/image-coffee-thumbnail.jpg",
				Mobile:    "https://orderfoodonline.deno.dev/public/images/image-coffee-mobile.jpg",
				Tablet:    "https://orderfoodonline.deno.dev/public/images/image-coffee-tablet.jpg",
				Desktop:   "https://orderfoodonline.deno.dev/public/images/image-coffee-desktop.jpg",
			},
		},
	}
}
