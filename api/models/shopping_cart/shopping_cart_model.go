package shoppingcartmodel

import "time"

type Status string

const (
	Pending Status = "pending"
	Paid    Status = "paid"
)

type ShoppingCartModel struct {
	ID        int
	UserID    *int
	Freight   float64
	Discount  float64
	SubTotal  float64
	Total     float64
	Status    Status
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
	Items     *[]ShoppingCartItemModel
}
