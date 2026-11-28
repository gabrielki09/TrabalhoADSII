package attributedefinitionsrequest

import (
	"fmt"
	"oriental-systems/internal/apperrors"
	mxl "oriental-systems/internal/constants/max_len"
	attributedefinitionmodel "oriental-systems/models/attribute_definition"
	"strings"
	"unicode/utf8"
)

type AttributeDefinitionRequest struct {
	CategoryID *int                              `json:"category_id"`
	ProductID  *int                              `json:"product_id"`
	Name       string                            `json:"name"`
	Key        string                            `json:"key"`
	DataType   attributedefinitionmodel.DataType `json:"data_type"`
}

type AttributeDefinitionUpdateRequest struct {
	Name *string `json:"name"`
	Key  *string `json:"key"`
}

func validateCategoryID(errors apperrors.ValidationErrors, id int) {
	if id <= 0 {
		errors["category_id"] = append(
			errors["category_id"],
			"O ID da categoria é obrigatório.",
		)
	}
}

func validateProductID(errors apperrors.ValidationErrors, id int) {
	if id <= 0 {
		errors["product_id"] = append(
			errors["product_id"],
			"O ID do produto é obrigatório.",
		)
	}
}

func validateName(errors apperrors.ValidationErrors, name string) {
	name = strings.TrimSpace(name)

	switch {
	case name == "":
		errors["name"] = append(
			errors["name"],
			"O nome do atributo é obrigatório.",
		)

	case utf8.RuneCountInString(name) > mxl.MAX_LEN_255:
		errors["name"] = append(
			errors["name"],
			fmt.Sprintf(
				"O nome do atributo deve ter no máximo %d caracteres.",
				mxl.MAX_LEN_255,
			),
		)
	}
}

func validateKey(errors apperrors.ValidationErrors, key string) {
	key = strings.TrimSpace(key)

	switch {
	case key == "":
		errors["key"] = append(
			errors["key"],
			"A chave do atributo é obrigatório.",
		)

	case utf8.RuneCountInString(key) > mxl.MAX_LEN_100:
		errors["key"] = append(
			errors["key"],
			fmt.Sprintf(
				"A chave do atributo deve ter no máximo %d caracteres.",
				mxl.MAX_LEN_100,
			),
		)
	}
}

func validateDataType(errors apperrors.ValidationErrors, dataType attributedefinitionmodel.DataType) {
	switch dataType {
	case attributedefinitionmodel.BOOLEAN,
		attributedefinitionmodel.NUMBER,
		attributedefinitionmodel.SELECT,
		attributedefinitionmodel.TEXT:
		return

	default:
		errors["data_type"] = append(
			errors["data_type"],
			"Tipo de dado inválido.",
		)

	}
}

func (a AttributeDefinitionRequest) Validated() apperrors.ValidationErrors {
	errors := apperrors.ValidationErrors{}

	if (a.CategoryID == nil) == (a.ProductID == nil) {
		errors["scope"] = append(
			errors["scope"],
			"Informe category_id ou product_id, mas não ambos.",
		)

		return errors
	}

	if a.CategoryID != nil {
		validateCategoryID(errors, *a.CategoryID)
	}

	if a.ProductID != nil {
		validateProductID(errors, *a.ProductID)
	}

	validateName(errors, a.Name)
	validateKey(errors, a.Key)
	validateDataType(errors, a.DataType)

	return errors
}

func (a AttributeDefinitionUpdateRequest) Validated() apperrors.ValidationErrors {
	errors := apperrors.ValidationErrors{}

	if a.Name != nil {
		validateName(errors, *a.Name)
	}

	if a.Key != nil {
		validateKey(errors, *a.Key)
	}

	return errors
}
