package shoppingcartresponse

import (
	shoppingcartmodel "oriental-systems/models/shopping_cart"
	"time"
)

type ShoppingCartItemResponse struct {
	ID             int                      `json:"id"`
	ShoppingCartID int                      `json:"shopping_cart_id"`
	ProductID      int                      `json:"product_id"`
	Price          float64                  `json:"price"`
	Amount         float64                  `json:"amount"`
	Freight        float64                  `json:"freight"`
	Discount       float64                  `json:"discount"`
	SubTotal       float64                  `json:"sub_total"`
	Total          float64                  `json:"total"`
	Status         shoppingcartmodel.Status `json:"status"`
	CreatedAt      time.Time                `json:"created_at"`
	UpdatedAt      time.Time                `json:"updated_at"`
	DeletedAt      *time.Time               `json:"deleted_at,omitempty"`
}

type ShoppingCartResponse struct {
	ID        int                        `json:"id"`
	UserID    *int                       `json:"user_id"`
	Freight   float64                    `json:"freight"`
	Discount  float64                    `json:"discount"`
	SubTotal  float64                    `json:"sub_total"`
	Total     float64                    `json:"total"`
	Status    shoppingcartmodel.Status   `json:"status"`
	CreatedAt time.Time                  `json:"created_at"`
	UpdatedAt time.Time                  `json:"updated_at"`
	DeletedAt *time.Time                 `json:"deleted_at,omitempty"`
	Items     []ShoppingCartItemResponse `json:"items,omitempty"`
}
