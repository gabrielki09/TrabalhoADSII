package attributedefinitionmodel

import "time"

type DataType string

const (
	TEXT    DataType = "text"
	NUMBER  DataType = "number"
	BOOLEAN DataType = "boolean"
	SELECT  DataType = "select"
)

type AttributeDefinitionModel struct {
	ID         int
	CategoryID *int
	ProductID  *int
	Name       string
	Key        string
	DataType   DataType
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  *time.Time
}
