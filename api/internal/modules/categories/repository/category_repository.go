package repository

import (
	"context"
	"errors"
	"oriental-systems/internal/apperrors"
	categoriesrequest "oriental-systems/internal/http/request/categories"
	"oriental-systems/internal/logger"
	categorymodel "oriental-systems/models/category"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CategoryRepository struct {
	db *pgxpool.Pool
}

func NewCategoryRepository(db *pgxpool.Pool) *CategoryRepository {
	return &CategoryRepository{
		db: db,
	}
}

func (c *CategoryRepository) GetAll(ctx context.Context) ([]categorymodel.CategoryModel, error) {
	var categories []categorymodel.CategoryModel

	categoriesRows, err := c.db.Query(
		ctx,
		`
			SELECT 
				id,
				name,
				created_at,
				updated_at,
				deleted_at
			FROM
				categories
			WHERE	
				deleted_at IS NULL
		`,
	)

	if err != nil {
		logger.Error("Erro ao exceutar o select:", err)
		return []categorymodel.CategoryModel{}, err
	}

	defer categoriesRows.Close()

	for categoriesRows.Next() {
		var category categorymodel.CategoryModel

		if err := categoriesRows.Scan(
			&category.ID,
			&category.Name,
			&category.CreatedAt,
			&category.UpdatedAt,
			&category.DeletedAt,
		); err != nil {
			logger.Error("Erro ao ler os dados do select:", err)
			return []categorymodel.CategoryModel{}, err
		}

		categories = append(categories, category)

	}

	if err := categoriesRows.Err(); err != nil {
		logger.Error("Erro ao iterar os dados do select:", err)
		return []categorymodel.CategoryModel{}, err
	}

	return categories, nil
}

func (c *CategoryRepository) Create(ctx context.Context, payload categoriesrequest.CategoryRequest) (category categorymodel.CategoryModel, err error) {
	err = c.db.QueryRow(
		ctx,
		`
			INSERT INTO categories 
				(name)
			VALUES
				($1)
			RETURNING
				id,
				name,
				created_at,
				updated_at
		`,
		payload.Name,
	).Scan(
		&category.ID,
		&category.Name,
		&category.CreatedAt,
		&category.UpdatedAt,
	)

	if err != nil {
		logger.Error("Erro ao criar a categoria:", err)

		return categorymodel.CategoryModel{}, err
	}

	return category, nil
}

func (c *CategoryRepository) FindById(ctx context.Context, categoryId int) (categorymodel.CategoryModel, error) {
	var category categorymodel.CategoryModel

	err := c.db.QueryRow(
		ctx,
		`
			SELECT 
				id,
				name,
				created_at,
				updated_at,
				deleted_at
			FROM
				categories
			WHERE
		 		id = $1
		`,
		categoryId,
	).Scan(
		&category.ID,
		&category.Name,
		&category.CreatedAt,
		&category.UpdatedAt,
		&category.DeletedAt,
	)

	if err != nil {
		logger.Error("Erro ao ler os dados da consulta:", err)

		if errors.Is(err, pgx.ErrNoRows) {
			logger.Error("O registro não foi localizado:", err)
			return categorymodel.CategoryModel{}, apperrors.ErrNotFound
		}

		return categorymodel.CategoryModel{}, err
	}

	return category, nil
}

func (c *CategoryRepository) Update(ctx context.Context, payload categoriesrequest.CategoryRequest, categoryId int) (category categorymodel.CategoryModel, err error) {
	if err := c.db.QueryRow(
		ctx,
		`
			UPDATE
				categories
			SET
				name = $2,				
			WHERE
				id = $1
			RETURNING
				id,
				name,
				created_at,
				updated_at
		`,
		categoryId,
		payload.Name,
	).Scan(
		&category.ID,
		&category.Name,
		&category.CreatedAt,
		&category.UpdatedAt,
	); err != nil {
		logger.Error("Erro ao alterar os dados da categoria:", err)
		return categorymodel.CategoryModel{}, err
	}

	return category, err
}

func (c *CategoryRepository) Delete(ctx context.Context, categoryId int) error {
	if _, err := c.db.Exec(
		ctx,
		`
			UPDATE
				categories
			SET
				updated_at = now(),
				deleted_at = now()
			WHERE
				id = $1	
		`,
		categoryId,
	); err != nil {
		logger.Error("Erro ao deletar a categoria:", err)
		return err
	}

	return nil
}

func (c *CategoryRepository) Active(ctx context.Context, categoryId int) error {
	if _, err := c.db.Exec(
		ctx,
		`
			UPDATE
				categories
			SET
				updated_at = now(),
				deleted_at = NULL
			WHERE
				id = $1
		`,
		categoryId,
	); err != nil {
		logger.Error("Erro ao ativar a categoria:", err)
		return err
	}

	return nil
}

func (c *CategoryRepository) ExistsActive(ctx context.Context, categoryID int) (bool, error) {
	var exists bool

	if err := c.db.QueryRow(
		ctx,
		`
			SELECT EXISTS(
				SELECT 1
				FROM categories c
				WHERE c.id = $1
					AND c.deleted_at IS NULL
			)
		`,
		categoryID,
	).Scan(&exists); err != nil {
		return false, err
	}

	return exists, nil
}
