package productresponse

import (
	productmodel "oriental-systems/models/product"
	"time"
)

type ProductResponse struct {
	ID               int                            `json:"id"`
	ProductImageType productmodel.ProductImageTypes `json:"product_image_type"`
	ProductImage     []byte                         `json:"product_image"`
	CategoryID       int                            `json:"category_id"`
	Name             string                         `json:"name"`
	Price            float64                        `json:"price"`
	Amount           float64                        `json:"amount"`
	CreatedAt        time.Time                      `json:"created_at"`
	UpdatedAt        time.Time                      `json:"updated_at"`
	DeletedAt        *time.Time                     `json:"deleted_at"`
}
