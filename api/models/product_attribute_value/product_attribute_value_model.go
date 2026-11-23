package productattributevaluemodel

import (
	"encoding/json"
	"time"
)

type ProductAttributeValueModel struct {
	ID                    int
	ProductID             int
	AttributeDefinitionID int
	Value                 json.RawMessage
	CreatedAt             time.Time
	UpdatedAt             time.Time
	DeletedAt             *time.Time
}
