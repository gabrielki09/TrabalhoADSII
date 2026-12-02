package services

import (
	"context"
	"encoding/json"
	"errors"

	"oriental-systems/internal/apperrors"
	"oriental-systems/internal/helpers/strhelper"
	transactionhelper "oriental-systems/internal/helpers/transaction"
	productsrequest "oriental-systems/internal/http/request/products"
	productresponse "oriental-systems/internal/http/response/products"
	"oriental-systems/internal/logger"
	productmapper "oriental-systems/internal/mapper/product"
	productmodel "oriental-systems/models/product"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository interface {
	GetAll(ctx context.Context) ([]productmodel.ProductModel, error)
	Create(ctx context.Context, tx pgx.Tx, product productsrequest.ProductRequest) (productmodel.ProductModel, error)
	CreateAttributeValue(ctx context.Context, tx pgx.Tx, productID int, attribute productsrequest.ProductAttributesRequest) error
	CheckAttributeDefinition(ctx context.Context, tx pgx.Tx, definitionID, productID, categoryID int, value json.RawMessage) error
	Update(ctx context.Context, tx pgx.Tx, payload productsrequest.ProductUpdateRequest, productID int) (productmodel.ProductModel, error)
	UpdateAttributeValue(ctx context.Context, tx pgx.Tx, attribute productsrequest.ProductAttributesUpdateRequest, productID int) error
	FindById(ctx context.Context, productID int) (*productmodel.ProductModel, error)
	Delete(ctx context.Context, productID int) error
	DeleteAttribute(ctx context.Context, tx pgx.Tx, attributeID, productID int) error
	Active(ctx context.Context, productID int) error
	ActiveAttribute(ctx context.Context, tx pgx.Tx, attributeID, productID int) error
}

type CategoryRepository interface {
	ExistsActive(ctx context.Context, categoryID int) (bool, error)
}

type ProductService struct {
	db                 *pgxpool.Pool
	repository         ProductRepository
	categoryRepository CategoryRepository
}

func NewProductService(
	repository ProductRepository,
	categoryRepository CategoryRepository,
	db *pgxpool.Pool,
) *ProductService {
	return &ProductService{
		db:                 db,
		repository:         repository,
		categoryRepository: categoryRepository,
	}
}

func (s *ProductService) GetAll(ctx context.Context) ([]productresponse.ProductResponse, error) {
	products, err := s.repository.GetAll(ctx)

	if err != nil {
		logger.Error("Erro ao consultar todos os produtos:", err)
		return nil, err
	}

	return productmapper.ToProductResponseList(products), nil
}

func (s *ProductService) Create(ctx context.Context, payload productsrequest.ProductRequest) (productresponse.ProductResponse, error) {
	validation := payload.Validated()

	if len(validation) > 0 {
		return productresponse.ProductResponse{}, apperrors.NewValidationError(validation)
	}

	exists, err := s.categoryRepository.ExistsActive(ctx, payload.CategoryID)
	if err != nil {
		return productresponse.ProductResponse{}, err
	}

	if !exists {
		return productresponse.ProductResponse{},
			apperrors.NewValidationError(apperrors.ValidationErrors{
				"category_id": {"A categoria informada não existe ou está inativa."},
			})
	}

	var product productmodel.ProductModel

	err = transactionhelper.WithTransaction(ctx, s.db, func(tx pgx.Tx) error {
		var err error

		if payload.ProductImage != nil {
			imageType := strhelper.GetSufixFileName(payload.ProductImageName)

			if imageType == "" {
				return apperrors.NewValidationError(apperrors.ValidationErrors{
					"product_image_name": {"Não foi possível extrair o tipo do arquivo."},
				})
			}

			payload.ProductImageType = imageType
		}

		product, err = s.repository.Create(ctx, tx, payload)
		if err != nil {
			return err
		}

		for _, attribute := range payload.Attributes {
			if err := s.repository.CheckAttributeDefinition(ctx, tx, attribute.AttributeDefinitionID, product.ID, product.CategoryID, attribute.Value); err != nil {
				return err
			}
			if err := s.repository.CreateAttributeValue(ctx, tx, product.ID, attribute); err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		logger.Error("Erro ao criar o produto:", err)
		return productresponse.ProductResponse{}, productWriteError(err)
	}

	return productmapper.ToProductResponse(product), nil
}

func (s *ProductService) Update(
	ctx context.Context,
	payload productsrequest.ProductUpdateRequest,
	productID int,
) (productresponse.ProductResponse, error) {
	validation := payload.Validated()

	if len(validation) > 0 {
		return productresponse.ProductResponse{}, apperrors.NewValidationError(validation)
	}

	if payload.CategoryID != nil {
		exists, err := s.categoryRepository.ExistsActive(ctx, *payload.CategoryID)
		if err != nil {
			return productresponse.ProductResponse{}, err
		}
		if !exists {
			return productresponse.ProductResponse{}, apperrors.NewValidationError(apperrors.ValidationErrors{
				"category_id": {"A categoria informada não existe ou está inativa."},
			})
		}
	}

	var product productmodel.ProductModel

	if err := transactionhelper.WithTransaction(
		ctx,
		s.db,
		func(tx pgx.Tx) error {
			var err error

			if payload.ProductImage != nil {
				imageType := strhelper.GetSufixFileName(payload.ProductImageName)

				if imageType == "" {
					return apperrors.NewValidationError(apperrors.ValidationErrors{
						"product_image_name": {"Não foi possível extrair o tipo do arquivo."},
					})
				}

				payload.ProductImageType = imageType
			}

			product, err = s.repository.Update(ctx, tx, payload, productID)
			if err != nil {
				return err
			}

			if payload.Attributes == nil {
				return nil
			}

			for _, attribute := range *payload.Attributes {
				value := attribute.Value
				if attribute.Delete {
					value = nil
				}
				if err := s.repository.CheckAttributeDefinition(ctx, tx, attribute.AttributeDefinitionID, productID, product.CategoryID, value); err != nil {
					return err
				}

				if attribute.Delete {
					if err := s.repository.DeleteAttribute(ctx, tx, attribute.AttributeDefinitionID, productID); err != nil {
						logger.Error("Erro ao deletar o atributo informado para deleção.", err)

						return err
					}

					continue
				}

				if err := s.repository.UpdateAttributeValue(
					ctx, tx, attribute, productID,
				); err != nil {
					return err
				}
			}

			return nil
		}); err != nil {

		return productresponse.ProductResponse{}, productWriteError(err)
	}

	return productmapper.ToProductResponse(product), nil
}

func productWriteError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		field := "reference"
		if pgErr.ConstraintName == "products_category_id_fkey" {
			field = "category_id"
		} else if pgErr.ConstraintName == "product_attribute_values_attribute_definition_id_fkey" {
			field = "attribute_definition_id"
		}
		return apperrors.NewValidationError(apperrors.ValidationErrors{
			field: {"A referência informada não existe."},
		})
	}
	return err
}

func (s *ProductService) FindById(ctx context.Context, productID int) (productresponse.ProductResponse, error) {
	product, err := s.repository.FindById(ctx, productID)

	if err != nil {
		logger.Error("Erro ao localizar o produto:", err)
		return productresponse.ProductResponse{}, err
	}

	if product == nil {
		return productresponse.ProductResponse{}, apperrors.ErrNotFound
	}

	return productmapper.ToProductResponse(*product), nil
}

func (s *ProductService) Delete(ctx context.Context, productID int) error {
	if err := s.repository.Delete(ctx, productID); err != nil {
		logger.Error("Erro ao deletar o produto:", err)
		return err
	}

	return nil
}

func (s *ProductService) Active(ctx context.Context, productID int) error {
	if err := s.repository.Active(ctx, productID); err != nil {
		logger.Error("Erro ao ativar o produto:", err)
		return err
	}

	return nil
}
