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

type ShoppingCartRepository struct {
	db *pgxpool.Pool
}

func NewShoppingCartRepository(db *pgxpool.Pool) *ShoppingCartRepository {
	return &ShoppingCartRepository{
		db: db,
	}
}

func (p *ShoppingCartRepository) Create(
	ctx context.Context,
	tx pgx.Tx,
	payload shoppingcartrequest.ShoppingCartRequest,
) (shoppingCart shoppingcartmodel.ShoppingCartModel, err error) {
	err = tx.QueryRow(
		ctx,
		`
			INSERT INTO products 
				(user_id, freight, discount, sub_total, total)
			VALUES
				($1, $2, $3, $4, $5)
			RETURNING
				id,
				user_id,
				freight,
				discount,
				sub_total,
				total,
				created_at,
				updated_at
		`,
		payload.UserID,
		payload.Freight,
		payload.Discount,
		payload.SubTotal,
		payload.Total,
	).Scan(
		&shoppingCart.ID,
		&shoppingCart.UserID,
		&shoppingCart.Freight,
		&shoppingCart.Discount,
		&shoppingCart.SubTotal,
		&shoppingCart.Total,
		&shoppingCart.CreatedAt,
		&shoppingCart.UpdatedAt,
	)

	if err != nil {
		logger.Error("Erro ao criar o produto:", err)
		return shoppingcartmodel.ShoppingCartModel{}, err
	}

	return shoppingCart, nil
}

func (p *ShoppingCartRepository) CreateItem(
	ctx context.Context,
	tx pgx.Tx,
	payload shoppingcartrequest.ShoppingCartItemsRequest,
) error {
	if _, err := tx.Exec(
		ctx,
		`
			INSERT INTO shopping_cart_items
				(shopping_cart_id, product_id, amount, discount, freight, sub_total, total)
			VALUES
				($1, $2, $3, $4, $5)
		`,
		payload.ShoppingCartID,
		payload.ProductID,
		payload.Amount,
		payload.Discount,
		payload.Freight,
		payload.SubTotal,
		payload.Total,
	); err != nil {
		logger.Error("Erro ao criar o produto:", err)
		return err
	}

	return nil
}

func (p *ShoppingCartRepository) Update(
	ctx context.Context,
	tx pgx.Tx,
	payload shoppingcartrequest.ShoppingCartRequest,
	shoppingCartID int,
) (shoppingCart shoppingcartmodel.ShoppingCartModel, err error) {
	err = tx.QueryRow(
		ctx,
		`
			UPDATE shopping_cart
			SET
				discount = $2, 
				freight = $3, 
				sub_total = $4, 
				total = $5				
			WHERE
				id = $1 AND deleted_at IS NULL
			RETURNING
				id,
				user_id,
				freight,
				discount,
				sub_total,
				total,
				created_at,
				updated_at
		`,
		shoppingCartID,
		payload.Discount,
		payload.Freight,
		payload.SubTotal,
		payload.Total,
	).Scan(
		&shoppingCart.ID,
		&shoppingCart.UserID,
		&shoppingCart.Freight,
		&shoppingCart.Discount,
		&shoppingCart.SubTotal,
		&shoppingCart.Total,
		&shoppingCart.CreatedAt,
		&shoppingCart.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return shoppingcartmodel.ShoppingCartModel{}, apperrors.ErrNotFound
	}
	if err != nil {
		logger.Error("Erro ao alterar o produto:", err)
		return shoppingcartmodel.ShoppingCartModel{}, err
	}

	return shoppingCart, nil
}

func (p *ShoppingCartRepository) UpdateItem(
	ctx context.Context,
	tx pgx.Tx,
	payload shoppingcartrequest.ShoppingCartItemsRequest,
	shoppingCartID int,
) error {
	_, err := tx.Exec(
		ctx,
		`
			UPDATE shopping_cart_items
			SET
				discount = $2, 
				freight = $3, 
				sub_total = $4, 
				total = $5				
			WHERE
				shopping_cart_id = $1 AND deleted_at IS NULL
		`,
		shoppingCartID,
		payload.Discount,
		payload.Freight,
		payload.SubTotal,
		payload.Total,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return apperrors.ErrNotFound
	}
	if err != nil {
		logger.Error("Erro ao alterar o produto:", err)
		return err
	}

	return nil
}

func (p *ShoppingCartRepository) Delete(ctx context.Context, shoppingCartID int) error {
	if _, err := p.db.Exec(
		ctx,
		`
			UPDATE
				shopping_cart
			SET
				updated_at = now(),
				deleted_at = now()
			WHERE
				id = $1	
		`,
		shoppingCartID,
	); err != nil {
		logger.Error("Erro ao deletar o carrinho de compra:", err)
		return err
	}

	return nil
}
