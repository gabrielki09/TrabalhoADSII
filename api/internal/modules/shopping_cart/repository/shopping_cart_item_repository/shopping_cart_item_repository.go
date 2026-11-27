package repository

import (
	"context"
	"errors"
	"oriental-systems/internal/apperrors"
	shoppingcartrequest "oriental-systems/internal/http/request/shopping_cart"
	"oriental-systems/internal/logger"
	shoppingcartmodel "oriental-systems/models/shopping_cart"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ShoppingCartItemRepository struct {
	db *pgxpool.Pool
}

func NewShoppingCartItemRepository(db *pgxpool.Pool) *ShoppingCartItemRepository {
	return &ShoppingCartItemRepository{
		db: db,
	}
}

func (s *ShoppingCartItemRepository) CreateItem(
	ctx context.Context,
	tx pgx.Tx,
	payload shoppingcartrequest.ShoppingCartItemsRequest,
) (float64, float64, error) {
	var subTotal float64
	var total float64

	if err := tx.QueryRow(
		ctx,
		`
			INSERT INTO shopping_cart_items
				(shopping_cart_id, product_id, price, amount, discount, freight, sub_total, total)
			VALUES
				($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING
				sub_total,
				total
		`,
		payload.ShoppingCartID,
		payload.ProductID,
		payload.Price,
		payload.Amount,
		payload.Discount,
		payload.Freight,
		payload.SubTotal,
		payload.Total,
	).Scan(
		&subTotal,
		&total,
	); err != nil {
		logger.Error("Erro ao criar o produto:", err)
		return 0, 0, err
	}

	return subTotal, total, nil
}

func (s *ShoppingCartItemRepository) UpdateItem(
	ctx context.Context,
	tx pgx.Tx,
	shoppingCartID int,
) error {
	_, err := tx.Exec(
		ctx,
		`
			UPDATE
				shopping_cart_items
			SET
				status = $2
			WHERE
				shopping_cart_id = $1
		`,
		shoppingCartID,
		shoppingcartmodel.Paid,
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

func (s *ShoppingCartItemRepository) DeleteItem(
	ctx context.Context,
	tx pgx.Tx,
	shoppingCartID,
	productID int,
) error {
	_, err := tx.Exec(
		ctx,
		`
			UPDATE
				shopping_cart_items
			SET
				deleted_at = now()
			WHERE
				shopping_cart_id = $1 AND
				product_id = $2
		`,
		shoppingCartID,
		productID,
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
