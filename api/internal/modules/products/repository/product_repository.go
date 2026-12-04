package repository

import (
	"context"
	"encoding/json"
	"errors"

	"oriental-systems/internal/apperrors"
	productsrequest "oriental-systems/internal/http/request/products"
	"oriental-systems/internal/logger"
	attributedefinitionmodel "oriental-systems/models/attribute_definition"
	productmodel "oriental-systems/models/product"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository struct {
	db *pgxpool.Pool
}

func NewProductRepository(db *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{
		db: db,
	}
}

func (p *ProductRepository) GetAll(ctx context.Context) ([]productmodel.ProductModel, error) {
	var products []productmodel.ProductModel

	productsRows, err := p.db.Query(
		ctx,
		`
			SELECT 
				id,
				COALESCE(product_image_type, '') AS product_image_type,
				COALESCE(product_image, '\x'::bytea) AS product_image,
				category_id,
				name,
				price,
				amount,
				created_at,
				updated_at,
				deleted_at
			FROM
				products
			WHERE	
				deleted_at IS NULL
		`,
	)

	if err != nil {
		logger.Error("Erro ao exceutar o select:", err)
		return []productmodel.ProductModel{}, err
	}

	defer productsRows.Close()

	for productsRows.Next() {
		var product productmodel.ProductModel

		if err := productsRows.Scan(
			&product.ID,
			&product.ProductImageType,
			&product.ProductImage,
			&product.CategoryID,
			&product.Name,
			&product.Price,
			&product.Amount,
			&product.CreatedAt,
			&product.UpdatedAt,
			&product.DeletedAt,
		); err != nil {
			logger.Error("Erro ao ler os dados do select:", err)
			return []productmodel.ProductModel{}, err
		}

		products = append(products, product)

	}

	if err := productsRows.Err(); err != nil {
		logger.Error("Erro ao iterar os dados do select:", err)
		return []productmodel.ProductModel{}, err
	}

	return products, nil
}

func (p *ProductRepository) Create(
	ctx context.Context,
	tx pgx.Tx,
	payload productsrequest.ProductRequest,
) (product productmodel.ProductModel, err error) {
	err = tx.QueryRow(
		ctx,
		`
			INSERT INTO products 
				(product_image_type, product_image, category_id, name, price, amount)
			VALUES
				($1, $2, $3, $4, $5, $6)
			RETURNING
				id,
				category_id,
				name,
				price,
				amount,
				created_at,
				updated_at
		`,
		payload.ProductImageType,
		payload.ProductImage,
		payload.CategoryID,
		payload.Name,
		payload.Price,
		payload.Amount,
	).Scan(
		&product.ID,
		&product.CategoryID,
		&product.Name,
		&product.Price,
		&product.Amount,
		&product.CreatedAt,
		&product.UpdatedAt,
	)

	if err != nil {
		logger.Error("Erro ao criar o produto:", err)
		return productmodel.ProductModel{}, err
	}

	return product, nil
}

func (p *ProductRepository) CreateAttributeValue(
	ctx context.Context,
	tx pgx.Tx,
	productID int,
	attribute productsrequest.ProductAttributesRequest,
) error {
	if _, err := tx.Exec(
		ctx,
		`
			INSERT INTO product_attribute_values 
				(product_id, attribute_definition_id, value)
			VALUES
					($1, $2, $3::jsonb)
		`,
		productID,
		attribute.AttributeDefinitionID,
		string(attribute.Value),
	); err != nil {
		return err
	}

	return nil
}

func (p *ProductRepository) CheckAttributeDefinition(ctx context.Context, tx pgx.Tx, definitionID, productID, categoryID int, value json.RawMessage) error {
	var dataType attributedefinitionmodel.DataType
	err := tx.QueryRow(ctx, `
		SELECT data_type FROM attribute_definitions
		WHERE id = $1 AND deleted_at IS NULL
		  AND (product_id = $2 OR category_id = $3)
		FOR SHARE
	`, definitionID, productID, categoryID).Scan(&dataType)
	if errors.Is(err, pgx.ErrNoRows) {
		return apperrors.NewValidationError(apperrors.ValidationErrors{
			"attribute_definition_id": {"A definição do atributo não existe ou não pertence ao produto ou à categoria."},
		})
	}
	if err != nil {
		return err
	}
	if value == nil { // Exclusão: o valor não é utilizado.
		return nil
	}
	var decoded any
	if err := json.Unmarshal(value, &decoded); err != nil {
		return apperrors.NewValidationError(apperrors.ValidationErrors{"value": {"JSON inválido."}})
	}
	valid := false
	switch dataType {
	case attributedefinitionmodel.TEXT, attributedefinitionmodel.SELECT:
		_, valid = decoded.(string)
	case attributedefinitionmodel.NUMBER:
		_, valid = decoded.(float64)
	case attributedefinitionmodel.BOOLEAN:
		_, valid = decoded.(bool)
	}
	if !valid {
		return apperrors.NewValidationError(apperrors.ValidationErrors{"value": {"O valor não corresponde ao tipo da definição do atributo."}})
	}
	return nil
}

func (p *ProductRepository) FindById(ctx context.Context, productID int) (*productmodel.ProductModel, error) {
	var product productmodel.ProductModel

	err := p.db.QueryRow(
		ctx,
		`
			SELECT 
				id,
				COALESCE(product_image_type, '') AS product_image_type,
				COALESCE(product_image, '\x'::bytea) AS product_image,
				category_id,
				name,
				price,
				amount,
				created_at,
				updated_at,
				deleted_at
			FROM
				products
			WHERE
				id = $1 AND deleted_at IS NULL
		`,
		productID,
	).Scan(
		&product.ID,
		&product.ProductImageType,
		&product.ProductImage,
		&product.CategoryID,
		&product.Name,
		&product.Price,
		&product.Amount,
		&product.CreatedAt,
		&product.UpdatedAt,
		&product.DeletedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			logger.Error("O registro não foi localizado:", err)
			return nil, apperrors.ErrNotFound
		}

		return nil, err
	}

	return &product, nil
}

func (p *ProductRepository) Update(
	ctx context.Context,
	tx pgx.Tx,
	payload productsrequest.ProductUpdateRequest,
	productID int,
) (product productmodel.ProductModel, err error) {
	err = tx.QueryRow(
		ctx,
		`
			UPDATE products
			SET
				product_image_type = COALESCE($2, product_image_type),
				product_image = COALESCE($3, product_image),
				category_id = COALESCE($4::integer, category_id),
				name = COALESCE($5::varchar, name),
				price = COALESCE($6::numeric, price),
				amount = COALESCE($7::numeric, amount),
				updated_at = now()
			WHERE
					id = $1 AND deleted_at IS NULL
			RETURNING
				id,
				category_id,
				name,
				price,
				amount,
				created_at,
				updated_at
		`,
		productID,
		payload.ProductImageType,
		payload.ProductImage,
		payload.CategoryID,
		payload.Name,
		payload.Price,
		payload.Amount,
	).Scan(
		&product.ID,
		&product.CategoryID,
		&product.Name,
		&product.Price,
		&product.Amount,
		&product.CreatedAt,
		&product.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return productmodel.ProductModel{}, apperrors.ErrNotFound
	}
	if err != nil {
		logger.Error("Erro ao alterar o produto:", err)
		return productmodel.ProductModel{}, err
	}

	return product, err
}

func (p *ProductRepository) UpdateAttributeValue(
	ctx context.Context,
	tx pgx.Tx,
	attribute productsrequest.ProductAttributesUpdateRequest,
	productID int,
) error {
	_, err := tx.Exec(
		ctx,
		`
			INSERT INTO product_attribute_values
				(product_id, attribute_definition_id, value)
			VALUES ($1, $2, $3::jsonb)
			ON CONFLICT (product_id, attribute_definition_id)
			DO UPDATE SET
				value = EXCLUDED.value,
				deleted_at = NULL,
				updated_at = now()
		`,
		productID,
		attribute.AttributeDefinitionID,
		string(attribute.Value),
	)

	return err
}

func (p *ProductRepository) Delete(ctx context.Context, productID int) error {
	if _, err := p.db.Exec(
		ctx,
		`
			UPDATE
				products
			SET
				updated_at = now(),
				deleted_at = now()
			WHERE
				id = $1	
		`,
		productID,
	); err != nil {
		logger.Error("Erro ao deletar os o produto:", err)
		return err
	}

	return nil
}

func (p *ProductRepository) DeleteAttribute(ctx context.Context, tx pgx.Tx, attributeID, productID int) error {
	result, err := tx.Exec(
		ctx,
		`
			UPDATE
				product_attribute_values
			SET
				updated_at = now(),
				deleted_at = now()
			WHERE
					attribute_definition_id = $1 AND
				product_id = $2
					AND deleted_at IS NULL

		`,
		attributeID,
		productID,
	)
	if err != nil {
		logger.Error("Erro ao deletar os o produto:", err)
		return err
	}
	if result.RowsAffected() == 0 {
		return apperrors.ErrNotFound
	}

	return nil
}

func (p *ProductRepository) Active(ctx context.Context, productID int) error {
	if _, err := p.db.Exec(
		ctx,
		`
			UPDATE
				products
			SET
				updated_at = now(),
				deleted_at = NULL
			WHERE
				id = $1
		`,
		productID,
	); err != nil {
		logger.Error("Erro ao ativar o produto:", err)
		return err
	}

	return nil
}

func (p *ProductRepository) ActiveAttribute(ctx context.Context, tx pgx.Tx, attributeID, productID int) error {
	result, err := tx.Exec(
		ctx,
		`
			UPDATE
				product_attribute_values
			SET
				updated_at = now(),
				deleted_at = NULL
			WHERE
					attribute_definition_id = $1 AND product_id = $2 AND deleted_at IS NOT NULL
		`,
		attributeID,
		productID,
	)
	if err != nil {
		logger.Error("Erro ao ativar o produto:", err)
		return err
	}
	if result.RowsAffected() == 0 {
		return apperrors.ErrNotFound
	}

	return nil
}

func (p *ProductRepository) FindForUpdate(ctx context.Context, productID int) (*productmodel.ProductModel, error) {
	var product productmodel.ProductModel

	err := p.db.QueryRow(
		ctx,
		`
			SELECT 
				id,
				COALESCE(product_image_type, '') AS product_image_type,
				COALESCE(product_image, '\x'::bytea) AS product_image,
				category_id,
				name,
				price,
				amount,
				created_at,
				updated_at,
				deleted_at
			FROM
				products
			WHERE
				id = $1 AND deleted_at IS NULL
			FOR UPDATE;
		`,
		productID,
	).Scan(
		&product.ID,
		&product.ProductImageType,
		&product.ProductImage,
		&product.CategoryID,
		&product.Name,
		&product.Price,
		&product.Amount,
		&product.CreatedAt,
		&product.UpdatedAt,
		&product.DeletedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			logger.Error("O registro não foi localizado:", err)
			return nil, apperrors.ErrNotFound
		}

		return nil, err
	}

	return &product, nil
}

func (p *ProductRepository) DiscountAmount(ctx context.Context, tx pgx.Tx, productID int, amount float64) error {
	_, err := tx.Exec(
		ctx,
		`
			UPDATE	
				products
			SET
				amount = amount - $2
			WHERE	
				id = $1
		`,
		productID,
		amount,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			logger.Error("O registro não foi localizado:", err)
			return apperrors.ErrNotFound
		}

		return err
	}

	return nil
}
