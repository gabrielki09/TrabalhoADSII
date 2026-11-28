package categoryattributemodel

import "time"

type CategoryAttributeModel struct {
	ID                    int
	CategoryID            int
	AttributeDefinitionID int
	IsRequired            bool
	CreatedAt             time.Time
	UpdatedAt             time.Time
}
