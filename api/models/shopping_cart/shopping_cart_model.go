package shoppingcartmodel

import "time"

type ShoppingCartModel struct {
	ID        int
	UserID    *int
	Freight   float64
	Discount  float64
	SubTotal  float64
	Total     float64
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time

	Items *[]ShoppingCartItemModel
}
