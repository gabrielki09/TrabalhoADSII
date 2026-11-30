package controller

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"oriental-systems/internal/apperrors"
	"oriental-systems/internal/helpers/getidpath"
	"oriental-systems/internal/helpers/response"
	"oriental-systems/internal/http/httpx"
	productsrequest "oriental-systems/internal/http/request/products"
	productresponse "oriental-systems/internal/http/response/products"
	"oriental-systems/internal/logger"
)

type ProductService interface {
	GetAll(context.Context) ([]productresponse.ProductResponse, error)
	Create(context.Context, productsrequest.ProductRequest) (productresponse.ProductResponse, error)
	Update(context.Context, productsrequest.ProductUpdateRequest, int) (productresponse.ProductResponse, error)
	FindById(context.Context, int) (productresponse.ProductResponse, error)
	Delete(context.Context, int) error
	Active(context.Context, int) error
}

type ProductController struct {
	service ProductService
}

func NewProductController(service ProductService) *ProductController {
	return &ProductController{
		service: service,
	}
}

func (p *ProductController) GetAll(w http.ResponseWriter, r *http.Request) {
	logger.Info("ProductController - GetAll")

	products, err := p.service.GetAll(r.Context())
	if err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.ErrorResponse(
			"Erro ao retornar todos os produtos.",
			map[string]any{"error": err.Error()},
		))
		return
	}

	response.WriteJSON(w, http.StatusOK, response.SuccessResponse(
		"Todos os produtos.",
		products,
	))
}

func (p *ProductController) Create(w http.ResponseWriter, r *http.Request) {
	var payload productsrequest.ProductRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&payload); err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.ErrorResponse(
			"Erro ao ler os dados.",
			httpx.DecodeErrorMessage(err),
		))

		return
	}

	product, err := p.service.Create(r.Context(), payload)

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
			"Erro ao cadastrar o produto.",
			map[string]any{"error": err.Error()},
		))
		return
	}

	response.WriteJSON(w, http.StatusCreated, response.SuccessResponse(
		"Produto cadastrada com sucesso!",
		map[string]any{"product": product},
	))
}

func (p *ProductController) Update(w http.ResponseWriter, r *http.Request) {
	var payload productsrequest.ProductUpdateRequest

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
			"Erro ao ler o identificador do produto.",
			map[string]any{"error": err.Error()},
		))
		return
	}

	product, err := p.service.Update(r.Context(), payload, id)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			response.WriteJSON(w, http.StatusNotFound, response.ErrorResponse(
				"Produto não localizado.", map[string]any{},
			))
			return
		}
		var validationErr *apperrors.ValidationError

		if errors.As(err, &validationErr) {
			response.WriteJSON(w, http.StatusUnprocessableEntity, response.ErrorResponse(
				"Erro de validação.",
				validationErr.Errors,
			))
			return
		}

		response.WriteJSON(w, http.StatusBadRequest, response.ErrorResponse(
			"Erro ao alterar o produto.",
			map[string]any{"error": err.Error()},
		))
		return
	}

	response.WriteJSON(w, http.StatusOK, response.SuccessResponse(
		"Produto alterada com sucesso!",
		map[string]any{"product": product},
	))
}

func (p *ProductController) FindById(w http.ResponseWriter, r *http.Request) {
	id, err := getidpath.GetIdPath(r)

	if err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.ErrorResponse(
			"Erro ao ler o identificador do produto.",
			map[string]any{"error": err.Error()},
		))
		return
	}

	product, err := p.service.FindById(r.Context(), id)

	if err != nil {
		if err == apperrors.ErrNotFound {
			response.WriteJSON(w, http.StatusNotFound, response.ErrorResponse(
				"Produto não localizada",
				map[string]any{},
			))
			return
		}

		response.WriteJSON(w, http.StatusBadRequest, response.ErrorResponse(
			"Erro ao localizar o produto",
			map[string]any{"error": err.Error()},
		))
		return
	}

	response.WriteJSON(w, http.StatusOK, response.SuccessResponse(
		"Produto localizada com sucesso!",
		map[string]any{"product": product},
	))
}

func (p *ProductController) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := getidpath.GetIdPath(r)

	if err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.ErrorResponse(
			"Erro ao ler o identificador do produto.",
			map[string]any{"error": err.Error()},
		))
		return
	}

	if err := p.service.Delete(r.Context(), id); err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.ErrorResponse(
			"Erro ao desativar o produto.",
			map[string]any{"error": err.Error()},
		))
		return
	}

	response.WriteJSON(w, http.StatusOK, response.SuccessResponse(
		"Produto desativada com sucesso!",
		map[string]any{},
	))
}

func (p *ProductController) Active(w http.ResponseWriter, r *http.Request) {
	id, err := getidpath.GetIdPath(r)

	if err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.ErrorResponse(
			"Erro ao ler o identificador do produto.",
			map[string]any{"error": err.Error()},
		))
		return
	}

	if err := p.service.Active(r.Context(), id); err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.ErrorResponse(
			"Erro ao ativar o produto.",
			map[string]any{"error": err.Error()},
		))
		return
	}

	response.WriteJSON(w, http.StatusOK, response.SuccessResponse(
		"Operação realizada com sucesso.",
		map[string]any{},
	))
}
