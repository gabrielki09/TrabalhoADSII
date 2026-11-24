package shoppingcartmodel

import "time"

type ShoppingCartItemModel struct {
	ID             int
	ShoppingCartID int
	ProductID      int
	Price          float64
	Amount         float64
	Freight        float64
	Discount       float64
	SubTotal       float64
	Total          float64
	Status         Status
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}
