package services

import (
	"context"
	"errors"
	"oriental-systems/internal/apperrors"
	attributedefinitionsrequest "oriental-systems/internal/http/request/attribute_definitions"
	attributedefinitionresponse "oriental-systems/internal/http/response/attribute_definitions"
	"oriental-systems/internal/logger"
	attributedefinitionmapper "oriental-systems/internal/mapper/attribute_definitions"
	attributedefinitionmodel "oriental-systems/models/attribute_definition"

	"github.com/jackc/pgx/v5/pgconn"
)

type AttributeDefinitionRepository interface {
	GetAll(ctx context.Context) ([]attributedefinitionmodel.AttributeDefinitionModel, error)
	Create(ctx context.Context, product attributedefinitionsrequest.AttributeDefinitionRequest) (attributedefinitionmodel.AttributeDefinitionModel, error)
	Update(ctx context.Context, payload attributedefinitionsrequest.AttributeDefinitionUpdateRequest, attributeDefinitionID int) (attributedefinitionmodel.AttributeDefinitionModel, error)
	FindById(ctx context.Context, attributeDefinitionID int) (*attributedefinitionmodel.AttributeDefinitionModel, error)
	Delete(ctx context.Context, attributeDefinitionID int) error
	Active(ctx context.Context, attributeDefinitionID int) error
}

type AttributeDefinitionService struct {
	repository AttributeDefinitionRepository
}

func NewAttributeDefinitionService(repository AttributeDefinitionRepository) *AttributeDefinitionService {
	return &AttributeDefinitionService{
		repository: repository,
	}
}

func (a *AttributeDefinitionService) GetAll(ctx context.Context) ([]attributedefinitionresponse.AttributeDefinitionResponse, error) {
	attributeDefinitions, err := a.repository.GetAll(ctx)

	if err != nil {
		logger.Error("Erro ao consultar todas as definições de atributos:", err)
		return nil, err
	}

	return attributedefinitionmapper.ToAttributeDefinitionResponseList(attributeDefinitions), nil
}

func (a *AttributeDefinitionService) Create(ctx context.Context, payload attributedefinitionsrequest.AttributeDefinitionRequest) (attributedefinitionresponse.AttributeDefinitionResponse, error) {
	validation := payload.Validated()

	if len(validation) > 0 {
		return attributedefinitionresponse.AttributeDefinitionResponse{}, apperrors.NewValidationError(validation)
	}

	attributeDefinition, err := a.repository.Create(ctx, payload)
	if err != nil {
		logger.Error("Erro ao criar a definição de atributo:", err)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			field := "product_id"
			if payload.CategoryID != nil {
				field = "category_id"
			}
			return attributedefinitionresponse.AttributeDefinitionResponse{}, apperrors.NewValidationError(apperrors.ValidationErrors{
				field: {"A referência informada não existe."},
			})
		}
		return attributedefinitionresponse.AttributeDefinitionResponse{}, err
	}

	return attributedefinitionmapper.ToAttributeDefinitionResponse(attributeDefinition), nil
}

func (a *AttributeDefinitionService) Update(
	ctx context.Context,
	payload attributedefinitionsrequest.AttributeDefinitionUpdateRequest,
	attributeDefinitionID int,
) (attributedefinitionresponse.AttributeDefinitionResponse, error) {
	validation := payload.Validated()

	if len(validation) > 0 {
		return attributedefinitionresponse.AttributeDefinitionResponse{}, apperrors.NewValidationError(validation)
	}

	attributeDefinition, err := a.repository.Update(ctx, payload, attributeDefinitionID)
	if err != nil {
		return attributedefinitionresponse.AttributeDefinitionResponse{}, err
	}

	return attributedefinitionmapper.ToAttributeDefinitionResponse(attributeDefinition), nil
}

func (a *AttributeDefinitionService) FindById(ctx context.Context, attributeDefinitionID int) (attributedefinitionresponse.AttributeDefinitionResponse, error) {
	attributeDefinition, err := a.repository.FindById(ctx, attributeDefinitionID)

	if err != nil {
		logger.Error("Erro ao localizar a definição de atributo:", err)
		return attributedefinitionresponse.AttributeDefinitionResponse{}, err
	}

	if attributeDefinition == nil {
		return attributedefinitionresponse.AttributeDefinitionResponse{}, apperrors.ErrNotFound
	}

	return attributedefinitionmapper.ToAttributeDefinitionResponse(*attributeDefinition), nil
}

func (a *AttributeDefinitionService) Delete(ctx context.Context, attributeDefinitionID int) error {
	if err := a.repository.Delete(ctx, attributeDefinitionID); err != nil {
		logger.Error("Erro ao deletar a definição de atributo:", err)
		return err
	}

	return nil
}

func (a *AttributeDefinitionService) Active(ctx context.Context, attributeDefinitionID int) error {
	if err := a.repository.Active(ctx, attributeDefinitionID); err != nil {
		logger.Error("Erro ao ativar a definição de atributo:", err)
		return err
	}

	return nil
}
