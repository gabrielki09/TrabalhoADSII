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
	attributedefinitionsrequest "oriental-systems/internal/http/request/attribute_definitions"
	attributedefinitionresponse "oriental-systems/internal/http/response/attribute_definitions"
	"oriental-systems/internal/logger"
)

type AttributeDefinitionService interface {
	GetAll(context.Context) ([]attributedefinitionresponse.AttributeDefinitionResponse, error)
	Create(context.Context, attributedefinitionsrequest.AttributeDefinitionRequest) (attributedefinitionresponse.AttributeDefinitionResponse, error)
	Update(context.Context, attributedefinitionsrequest.AttributeDefinitionUpdateRequest, int) (attributedefinitionresponse.AttributeDefinitionResponse, error)
	FindById(context.Context, int) (attributedefinitionresponse.AttributeDefinitionResponse, error)
	Delete(context.Context, int) error
	Active(context.Context, int) error
}

type AttributeDefinitionController struct {
	service AttributeDefinitionService
}

func NewAttributeDefinitionController(service AttributeDefinitionService) *AttributeDefinitionController {
	return &AttributeDefinitionController{
		service: service,
	}
}

func (a *AttributeDefinitionController) GetAll(w http.ResponseWriter, r *http.Request) {
	logger.Info("AttributeDefinitionController - GetAll")

	attributeDefinitions, err := a.service.GetAll(r.Context())
	if err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.ErrorResponse(
			"Erro ao retornar todos os atributos.",
			map[string]any{"error": err.Error()},
		))
		return
	}

	response.WriteJSON(w, http.StatusOK, response.SuccessResponse(
		"Todos os atributos.",
		attributeDefinitions,
	))
}

func (a *AttributeDefinitionController) Create(w http.ResponseWriter, r *http.Request) {
	var payload attributedefinitionsrequest.AttributeDefinitionRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&payload); err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.ErrorResponse(
			"Erro ao ler os dados.",
			httpx.DecodeErrorMessage(err),
		))

		return
	}

	attributeDefinition, err := a.service.Create(r.Context(), payload)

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
			"Erro ao cadastrar o atributo.",
			map[string]any{"error": err.Error()},
		))
		return
	}

	response.WriteJSON(w, http.StatusCreated, response.SuccessResponse(
		"Atributo cadastrada com sucesso!",
		map[string]any{"attribute_definition": attributeDefinition},
	))
}

func (a *AttributeDefinitionController) Update(w http.ResponseWriter, r *http.Request) {
	var payload attributedefinitionsrequest.AttributeDefinitionUpdateRequest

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
			"Erro ao ler o identificador do atributo.",
			map[string]any{"error": err.Error()},
		))
		return
	}

	attributeDefinition, err := a.service.Update(r.Context(), payload, id)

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
			"Erro ao alterar o atributo.",
			map[string]any{"error": err.Error()},
		))
		return
	}

	response.WriteJSON(w, http.StatusOK, response.SuccessResponse(
		"Atributo alterada com sucesso!",
		map[string]any{"attribute_definition": attributeDefinition},
	))
}

func (a *AttributeDefinitionController) FindById(w http.ResponseWriter, r *http.Request) {
	id, err := getidpath.GetIdPath(r)

	if err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.ErrorResponse(
			"Erro ao ler o identificador do atributo.",
			map[string]any{"error": err.Error()},
		))
		return
	}

	attributeDefinition, err := a.service.FindById(r.Context(), id)

	if err != nil {
		if err == apperrors.ErrNotFound {
			response.WriteJSON(w, http.StatusNotFound, response.ErrorResponse(
				"Atributo não localizada",
				map[string]any{},
			))
			return
		}

		response.WriteJSON(w, http.StatusBadRequest, response.ErrorResponse(
			"Erro ao localizar o atributo",
			map[string]any{"error": err.Error()},
		))
		return
	}

	response.WriteJSON(w, http.StatusOK, response.SuccessResponse(
		"Atributo localizada com sucesso!",
		map[string]any{"attribute_definition": attributeDefinition},
	))
}

func (a *AttributeDefinitionController) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := getidpath.GetIdPath(r)

	if err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.ErrorResponse(
			"Erro ao ler o identificador do atributo.",
			map[string]any{"error": err.Error()},
		))
		return
	}

	if err := a.service.Delete(r.Context(), id); err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.ErrorResponse(
			"Erro ao desativar o atributo.",
			map[string]any{"error": err.Error()},
		))
		return
	}

	response.WriteJSON(w, http.StatusOK, response.SuccessResponse(
		"Atributo desativada com sucesso!",
		map[string]any{},
	))
}

func (a *AttributeDefinitionController) Active(w http.ResponseWriter, r *http.Request) {
	id, err := getidpath.GetIdPath(r)

	if err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.ErrorResponse(
			"Erro ao ler o identificador do atributo.",
			map[string]any{"error": err.Error()},
		))
		return
	}

	if err := a.service.Active(r.Context(), id); err != nil {
		response.WriteJSON(w, http.StatusBadRequest, response.ErrorResponse(
			"Erro ao ativar o atributo.",
			map[string]any{"error": err.Error()},
		))
		return
	}

	response.WriteJSON(w, http.StatusOK, response.SuccessResponse(
		"Operação realizada com sucesso.",
		map[string]any{},
	))
}
