package shoppingcartrequest

import (
	"fmt"
	"math"
	"oriental-systems/internal/apperrors"
)

type ShoppingCartItemsRequest struct {
	ShoppingCartID int     `json:"shopping_cart_id"`
	ProductID      int     `json:"product_id"`
	Price          float64 `json:"price"`
	Amount         float64 `json:"amount"`
	Freight        float64 `json:"freight"`
	Discount       float64 `json:"discount"`
	Delete         bool    `json:"delete"`
	SubTotal       float64 `json:"-"`
	Total          float64 `json:"-"`
}

type ShoppingCartRequest struct {
	UserID   *int                       `json:"user_id"`
	Freight  float64                    `json:"freight"`
	Discount float64                    `json:"discount"`
	Items    []ShoppingCartItemsRequest `json:"items"`
	SubTotal float64                    `json:"-"`
	Total    float64                    `json:"-"`
}

func validNonNegative(value float64) bool {
	return value >= 0 && !math.IsNaN(value) && !math.IsInf(value, 0)
}

func (r ShoppingCartRequest) Validated() apperrors.ValidationErrors {
	errors := apperrors.ValidationErrors{}

	if r.UserID != nil && *r.UserID <= 0 {
		errors["user_id"] = append(
			errors["user_id"],
			"O ID do usuário deve ser maior que zero.",
		)
	}

	if !validNonNegative(r.Freight) {
		errors["freight"] = append(
			errors["freight"],
			"O frete não pode ser negativo.",
		)
	}

	if !validNonNegative(r.Discount) {
		errors["discount"] = append(
			errors["discount"],
			"O desconto não pode ser negativo.",
		)
	}

	if len(r.Items) == 0 {
		errors["items"] = append(
			errors["items"],
			"O carrinho deve conter pelo menos um item.",
		)
	}

	seen := make(map[int]bool, len(r.Items))

	for i, item := range r.Items {
		field := fmt.Sprintf("items.%d", i)

		if item.ProductID <= 0 {
			key := field + ".product_id"
			errors[key] = append(errors[key], "O ID do produto é obrigatório.")
		} else if seen[item.ProductID] {
			key := field + ".product_id"
			errors[key] = append(errors[key], "O produto foi informado mais de uma vez.")
		} else {
			seen[item.ProductID] = true
		}

		if item.ShoppingCartID < 0 {
			key := field + ".shopping_cart_id"
			errors[key] = append(errors[key], "O ID do carrinho é inválido.")
		}

		if item.Delete {
			continue
		}

		if item.Amount <= 0 || math.IsNaN(item.Amount) || math.IsInf(item.Amount, 0) {
			key := field + ".amount"
			errors[key] = append(errors[key], "A quantidade deve ser maior que zero.")
		}

		if item.Price <= 0 || math.IsNaN(item.Price) || math.IsInf(item.Price, 0) {
			key := field + ".price"
			errors[key] = append(errors[key], "O preço deve ser maior que zero.")
		}

		if !validNonNegative(item.Freight) {
			key := field + ".freight"
			errors[key] = append(errors[key], "O frete não pode ser negativo.")
		}

		if !validNonNegative(item.Discount) {
			key := field + ".discount"
			errors[key] = append(errors[key], "O desconto não pode ser negativo.")
		}
	}

	return errors
}
