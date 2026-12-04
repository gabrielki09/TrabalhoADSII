package productsrequest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"oriental-systems/internal/apperrors"
	mxl "oriental-systems/internal/constants/max_len"
	productmodel "oriental-systems/models/product"
	"strings"
	"unicode/utf8"
)

type ProductAttributesRequest struct {
	AttributeDefinitionID int             `json:"attribute_definition_id"`
	Value                 json.RawMessage `json:"value"`
}

type ProductAttributesUpdateRequest struct {
	Delete                bool            `json:"delete"`
	AttributeDefinitionID int             `json:"attribute_definition_id"`
	Value                 json.RawMessage `json:"value"`
}

type ProductRequest struct {
	ProductImageType productmodel.ProductImageTypes
	ProductImageName string                     `json:"product_image_name"`
	ProductImage     *[]byte                    `json:"product_image"`
	CategoryID       int                        `json:"category_id"`
	Name             string                     `json:"name"`
	Price            float64                    `json:"price"`
	Amount           float64                    `json:"amount"`
	Attributes       []ProductAttributesRequest `json:"attributes"`
}

type ProductUpdateRequest struct {
	ProductImageType productmodel.ProductImageTypes
	ProductImageName string                            `json:"product_image_name"`
	ProductImage     *[]byte                           `json:"product_image"`
	CategoryID       *int                              `json:"category_id"`
	Name             *string                           `json:"name"`
	Price            *float64                          `json:"price"`
	Amount           *float64                          `json:"amount"`
	Attributes       *[]ProductAttributesUpdateRequest `json:"attributes"`
}

func validateCategoryID(errors apperrors.ValidationErrors, id int) {
	if id <= 0 {
		errors["category_id"] = append(
			errors["category_id"],
			"O ID da categoria é obrigatório.",
		)
	}
}

func validateName(errors apperrors.ValidationErrors, name string) {
	name = strings.TrimSpace(name)

	switch {
	case name == "":
		errors["name"] = append(
			errors["name"],
			"O nome do produto é obrigatório.",
		)

	case utf8.RuneCountInString(name) > mxl.MAX_LEN_100:
		errors["name"] = append(
			errors["name"],
			fmt.Sprintf(
				"O nome do produto deve ter no máximo %d caracteres.",
				mxl.MAX_LEN_100,
			),
		)
	}
}

func validatePositiveNumber(
	errors apperrors.ValidationErrors,
	field string,
	value float64,
	message string,
) {
	if value <= 0 || math.IsNaN(value) || math.IsInf(value, 0) {
		errors[field] = append(errors[field], message)
	}
}

func validateAttributes[T any](
	errors apperrors.ValidationErrors,
	attributes []T,
	fields func(T) (id int, value json.RawMessage, delete bool),
) {
	seen := make(map[int]bool, len(attributes))

	for i, attribute := range attributes {
		id, value, delete := fields(attribute)
		field := fmt.Sprintf("attributes.%d", i)

		if id <= 0 {
			key := field + ".attribute_definition_id"
			errors[key] = append(errors[key], "O ID do atributo é obrigatório.")
		} else if seen[id] {
			key := field + ".attribute_definition_id"
			errors[key] = append(errors[key], "O atributo foi informado mais de uma vez.")
		}

		if id > 0 {
			seen[id] = true
		}

		if delete {
			continue
		}

		value = bytes.TrimSpace(value)
		if len(value) == 0 ||
			bytes.Equal(value, []byte("null")) ||
			!json.Valid(value) {
			key := field + ".value"
			errors[key] = append(
				errors[key],
				"O valor do atributo é obrigatório e deve ser um JSON válido.",
			)
		}
	}
}

func validateProductImageSize(
	errors apperrors.ValidationErrors,
	field string,
	value []byte,
	message string,
) {
	if len(value) > mxl.MAX_IMAGE_SIZE {
		errors[field] = append(errors[field], message)

		return
	}
}

func validateProductImageName(
	errors apperrors.ValidationErrors,
	field string,
	value string,
) {
	if value == "" {
		errors[field] = append(errors[field], "O nome do arquivo de imagem deve ser informado")
		return
	}
}

func (p ProductRequest) Validated() apperrors.ValidationErrors {
	errors := apperrors.ValidationErrors{}

	validateCategoryID(errors, p.CategoryID)
	validateName(errors, p.Name)

	validatePositiveNumber(
		errors, "price", p.Price,
		"O preço do produto deve ser maior que zero.",
	)

	validatePositiveNumber(
		errors, "amount", p.Amount,
		"A qtde do produto deve ser maior que zero.",
	)

	validateAttributes(errors, p.Attributes,
		func(a ProductAttributesRequest) (int, json.RawMessage, bool) {
			return a.AttributeDefinitionID, a.Value, false
		},
	)

	if p.ProductImage != nil {
		image := *p.ProductImage

		if len(image) == 0 {
			errors["product_iamge"] = append(
				errors["product_iamge"],
				"O arquivo de imagem está vazio",
			)
		}

		validateProductImageSize(
			errors,
			"product_image",
			image,
			"A imagem do produto deve ter no máximo 5 MB.",
		)

		validateProductImageName(
			errors,
			"product_image_name",
			strings.TrimSpace(p.ProductImageName),
		)
	}

	return errors
}

func (p ProductUpdateRequest) Validated() apperrors.ValidationErrors {
	errors := apperrors.ValidationErrors{}

	if p.CategoryID != nil {
		validateCategoryID(errors, *p.CategoryID)
	}
	if p.Name != nil {
		validateName(errors, *p.Name)
	}
	if p.Price != nil {
		validatePositiveNumber(
			errors, "price", *p.Price,
			"O preço do produto deve ser maior que zero.",
		)
	}
	if p.Amount != nil {
		validatePositiveNumber(
			errors, "amount", *p.Amount,
			"A qtde do produto deve ser maior que zero.",
		)
	}

	if p.Attributes != nil {
		validateAttributes(errors, *p.Attributes,
			func(a ProductAttributesUpdateRequest) (int, json.RawMessage, bool) {
				return a.AttributeDefinitionID, a.Value, a.Delete
			},
		)
	}

	if p.ProductImage != nil {
		image := *p.ProductImage

		if len(image) == 0 {
			errors["product_iamge"] = append(
				errors["product_iamge"],
				"O arquivo de imagem está vazio",
			)
		}

		validateProductImageSize(
			errors,
			"product_image",
			image,
			"A imagem do produto deve ter no máximo 3 MB.",
		)

		validateProductImageName(
			errors,
			"product_image_name",
			strings.TrimSpace(p.ProductImageName),
		)
	}

	return errors
}
