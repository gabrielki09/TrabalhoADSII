package productmodel

import (
	productattributevaluemodel "oriental-systems/models/product_attribute_value"
	"time"
)

type ProductModel struct {
	ID         int
	CategoryID int
	Name       string
	Price      float64
	Amount     float64
	Attribute  []productattributevaluemodel.ProductAttributeValueModel
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  *time.Time
}
