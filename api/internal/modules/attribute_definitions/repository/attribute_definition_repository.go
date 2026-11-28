package repository

import (
	"context"
	"errors"

	"oriental-systems/internal/apperrors"
	attributedefinitionsrequest "oriental-systems/internal/http/request/attribute_definitions"
	"oriental-systems/internal/logger"
	attributedefinitionmodel "oriental-systems/models/attribute_definition"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AttributeDefinitionRepository struct {
	db *pgxpool.Pool
}

func NewAttributeDefinitionRepository(db *pgxpool.Pool) *AttributeDefinitionRepository {
	return &AttributeDefinitionRepository{
		db: db,
	}
}

func (a *AttributeDefinitionRepository) GetAll(
	ctx context.Context,
) ([]attributedefinitionmodel.AttributeDefinitionModel, error) {
	rows, err := a.db.Query(
		ctx,
		`
			SELECT
				id,
				category_id,
				product_id,
				name,
				"key",
				data_type,
				created_at,
				updated_at
			FROM attribute_definitions
			WHERE deleted_at IS NULL
		`,
	)
	if err != nil {
		logger.Error("Erro ao consultar as definições de atributos:", err)
		return nil, err
	}
	defer rows.Close()

	var definitions []attributedefinitionmodel.AttributeDefinitionModel

	for rows.Next() {
		var definition attributedefinitionmodel.AttributeDefinitionModel

		if err := rows.Scan(
			&definition.ID,
			&definition.CategoryID,
			&definition.ProductID,
			&definition.Name,
			&definition.Key,
			&definition.DataType,
			&definition.CreatedAt,
			&definition.UpdatedAt,
		); err != nil {
			logger.Error("Erro ao ler a definição de atributo:", err)
			return nil, err
		}

		definitions = append(definitions, definition)
	}

	if err := rows.Err(); err != nil {
		logger.Error("Erro ao iterar as definições de atributos:", err)
		return nil, err
	}

	return definitions, nil
}

func (a *AttributeDefinitionRepository) Create(
	ctx context.Context,
	payload attributedefinitionsrequest.AttributeDefinitionRequest,
) (definition attributedefinitionmodel.AttributeDefinitionModel, err error) {
	err = a.db.QueryRow(
		ctx,
		`
			INSERT INTO attribute_definitions
				(category_id, product_id, name, "key", data_type)
			VALUES
				($1, $2, $3, $4, $5)
			RETURNING
				id,
				category_id,
				product_id,
				name,
				"key",
				data_type,
				created_at,
				updated_at
		`,
		payload.CategoryID,
		payload.ProductID,
		payload.Name,
		payload.Key,
		payload.DataType,
	).Scan(
		&definition.ID,
		&definition.CategoryID,
		&definition.ProductID,
		&definition.Name,
		&definition.Key,
		&definition.DataType,
		&definition.CreatedAt,
		&definition.UpdatedAt,
	)

	if err != nil {
		logger.Error("Erro ao criar a definição de atributo:", err)
		return attributedefinitionmodel.AttributeDefinitionModel{}, err
	}

	return definition, nil
}

func (a *AttributeDefinitionRepository) FindById(
	ctx context.Context,
	attributeDefinitionID int,
) (*attributedefinitionmodel.AttributeDefinitionModel, error) {
	var definition attributedefinitionmodel.AttributeDefinitionModel

	err := a.db.QueryRow(
		ctx,
		`
			SELECT
				id,
				product_id,
				name,
				"key",
				data_type,
				created_at,
				updated_at
			FROM attribute_definitions
			WHERE id = $1
			  AND deleted_at IS NULL
		`,
		attributeDefinitionID,
	).Scan(
		&definition.ID,
		&definition.ProductID,
		&definition.Name,
		&definition.Key,
		&definition.DataType,
		&definition.CreatedAt,
		&definition.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperrors.ErrNotFound
	}
	if err != nil {
		logger.Error("Erro ao localizar a definição de atributo:", err)
		return nil, err
	}

	return &definition, nil
}

func (a *AttributeDefinitionRepository) Update(
	ctx context.Context,
	payload attributedefinitionsrequest.AttributeDefinitionUpdateRequest,
	attributeDefinitionID int,
) (definition attributedefinitionmodel.AttributeDefinitionModel, err error) {
	err = a.db.QueryRow(
		ctx,
		`
			UPDATE attribute_definitions
			SET
				name = COALESCE($2::varchar, name),
				"key" = COALESCE($3::varchar, "key"),
				updated_at = now()
			WHERE id = $1
			  AND deleted_at IS NULL
			RETURNING
				id,
				category_id,
				product_id,
				name,
				"key",
				data_type,
				created_at,
				updated_at
		`,
		attributeDefinitionID,
		payload.Name,
		payload.Key,
	).Scan(
		&definition.ID,
		&definition.CategoryID,
		&definition.ProductID,
		&definition.Name,
		&definition.Key,
		&definition.DataType,
		&definition.CreatedAt,
		&definition.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return attributedefinitionmodel.AttributeDefinitionModel{}, apperrors.ErrNotFound
	}
	if err != nil {
		logger.Error("Erro ao alterar a definição de atributo:", err)
		return attributedefinitionmodel.AttributeDefinitionModel{}, err
	}

	return definition, nil
}

func (a *AttributeDefinitionRepository) Delete(
	ctx context.Context,
	attributeDefinitionID int,
) error {
	result, err := a.db.Exec(
		ctx,
		`
			UPDATE attribute_definitions
			SET
				updated_at = now(),
				deleted_at = now()
			WHERE id = $1
			  AND deleted_at IS NULL
		`,
		attributeDefinitionID,
	)
	if err != nil {
		logger.Error("Erro ao excluir a definição de atributo:", err)
		return err
	}

	if result.RowsAffected() == 0 {
		return apperrors.ErrNotFound
	}

	return nil
}

func (a *AttributeDefinitionRepository) Active(
	ctx context.Context,
	attributeDefinitionID int,
) error {
	result, err := a.db.Exec(
		ctx,
		`
			UPDATE attribute_definitions
			SET
				updated_at = now(),
				deleted_at = NULL
			WHERE id = $1
			  AND deleted_at IS NOT NULL
		`,
		attributeDefinitionID,
	)
	if err != nil {
		logger.Error("Erro ao reativar a definição de atributo:", err)
		return err
	}

	if result.RowsAffected() == 0 {
		return apperrors.ErrNotFound
	}

	return nil
}
