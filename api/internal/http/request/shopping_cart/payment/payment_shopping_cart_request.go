package paymentshoppingcartrequest

import (
	"math"
	"oriental-systems/internal/apperrors"
)

type PaymentShoppingCartRequest struct {
	ShoppingCartID int     `json:"shopping_cart_id"`
	Amount         float64 `json:"amount"`
	PaymentFormID  int     `json:"payment_form_id"`
}

func validNonNegative(value float64) bool {
	return value >= 0 && !math.IsNaN(value) && !math.IsInf(value, 0)
}

func (p PaymentShoppingCartRequest) Validated() apperrors.ValidationErrors {
	errors := apperrors.ValidationErrors{}

	if p.ShoppingCartID <= 0 {
		errors["shopping_cart_id"] = append(
			errors["shopping_cart_id"],
			"O ID do carrinho deve ser maior que zero.",
		)
	}

	if p.PaymentFormID <= 0 {
		errors["payment_form_id"] = append(
			errors["payment_form_id"],
			"O ID da forma de pagamento deve ser maior que zero.",
		)
	}

	if !validNonNegative(p.Amount) {
		errors["amount"] = append(
			errors["amount"],
			"O valor pago não pode ser negativo.",
		)
	}

	return errors
}
