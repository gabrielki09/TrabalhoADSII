package controller

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"oriental-systems/internal/apperrors"
	"oriental-systems/internal/helpers/response"
	"oriental-systems/internal/http/httpx"
	shoppingcartrequest "oriental-systems/internal/http/request/shopping_cart"
	paymentshoppingcartrequest "oriental-systems/internal/http/request/shopping_cart/payment"
	shoppingcartresponse "oriental-systems/internal/http/response/shopping_cart"
)

type ShoppingCartService interface {
	Create(context.Context, shoppingcartrequest.ShoppingCartRequest) (shoppingcartresponse.ShoppingCartResponse, error)
	PayShoppingCart(context.Context, paymentshoppingcartrequest.PaymentShoppingCartRequest) (shoppingcartresponse.ShoppingCartResponse, error)
	// Update(context.Context, shoppingcartrequest.ShoppingCartRequest, int) (shoppingcartresponse.ShoppingCartResponse, error)
}

type ShoppingCartController struct {
	service ShoppingCartService
}

func NewShoppingCartController(service ShoppingCartService) *ShoppingCartController {
	return &ShoppingCartController{
		service: service,
	}
}

func (s *ShoppingCartController) PayShoppingCart(w http.ResponseWriter, r *http.Request) {
	var payload paymentshoppingcartrequest.PaymentShoppingCartRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&payload); err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.ErrorResponse(
			"Erro ao ler os dados.",
			httpx.DecodeErrorMessage(err),
		))

		return
	}

	shoppingCart, err := s.service.PayShoppingCart(r.Context(), payload)

	if err != nil {
		var validationErr *apperrors.ValidationError

		if errors.As(err, &validationErr) {
			response.WriteJSON(w, http.StatusUnprocessableEntity, response.ErrorResponse(
				"Erro de validação.",
				validationErr.Errors,
			))
			return
		}

		response.WriteJSON(w, http.StatusBadRequest, response.ErrorResponse(
			"Erro ao pagar o carrinho de compras.",
			map[string]any{"error": err.Error()},
		))
		return
	}

	response.WriteJSON(w, http.StatusCreated, response.SuccessResponse(
		"Carrinho de compras pago com sucesso!",
		map[string]any{"shopping_cart": shoppingCart},
	))
}

func (s *ShoppingCartController) Create(w http.ResponseWriter, r *http.Request) {
	var payload shoppingcartrequest.ShoppingCartRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&payload); err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.ErrorResponse(
			"Erro ao ler os dados.",
			httpx.DecodeErrorMessage(err),
		))

		return
	}

	shoppingCart, err := s.service.Create(r.Context(), payload)

	if err != nil {
		var validationErr *apperrors.ValidationError

		if errors.As(err, &validationErr) {
			response.WriteJSON(w, http.StatusUnprocessableEntity, response.ErrorResponse(
				"Erro de validação.",
				validationErr.Errors,
			))
			return
		}

		response.WriteJSON(w, http.StatusBadRequest, response.ErrorResponse(
			"Erro ao cadastrar o carrinho de compras.",
			map[string]any{"error": err.Error()},
		))
		return
	}

	response.WriteJSON(w, http.StatusCreated, response.SuccessResponse(
		"Carrinho de compras cadastrada com sucesso!",
		map[string]any{"shopping_cart": shoppingCart},
	))
}

/*
func (a *ShoppingCartController) Update(w http.ResponseWriter, r *http.Request) {
	var payload shoppingcartrequest.ShoppingCartRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&payload); err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.ErrorResponse(
			"Erro ao ler os dados.",
			httpx.DecodeErrorMessage(err),
		))

		return
	}

	id, err := getidpath.GetIdPath(r)

	if err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.ErrorResponse(
			"Erro ao ler o identificador do carrinho de compras.",
			map[string]any{"error": err.Error()},
		))
		return
	}

	shoppingCart, err := a.service.Update(r.Context(), payload, id)

	if err != nil {
		var validationErr *apperrors.ValidationError

		if errors.As(err, &validationErr) {
			response.WriteJSON(w, http.StatusUnprocessableEntity, response.ErrorResponse(
				"Erro de validação.",
				validationErr.Errors,
			))
			return
		}

		response.WriteJSON(w, http.StatusBadRequest, response.ErrorResponse(
			"Erro ao alterar o carrinho de compras.",
			map[string]any{"error": err.Error()},
		))
		return
	}

	response.WriteJSON(w, http.StatusOK, response.SuccessResponse(
		"Carrinho de compras alterada com sucesso!",
		map[string]any{"shopping_cart": shoppingCart},
	))
}
*/
