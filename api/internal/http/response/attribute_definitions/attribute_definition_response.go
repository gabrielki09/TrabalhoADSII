package attributedefinitionresponse

import (
	attributedefinitionmodel "oriental-systems/models/attribute_definition"
	"time"
)

type AttributeDefinitionResponse struct {
	ID         int                               `json:"id"`
	CategoryID *int                              `json:"category_id"`
	ProductID  *int                              `json:"product_id"`
	Name       string                            `json:"name"`
	Key        string                            `json:"key"`
	DataType   attributedefinitionmodel.DataType `json:"data_type"`
	CreatedAt  time.Time                         `json:"created_at"`
	UpdatedAt  time.Time                         `json:"updated_at"`
	DeletedAt  *time.Time                        `json:"deleted_at"`
}
