package repository

import (
	"context"
	"errors"

	"oriental-systems/internal/apperrors"
	shoppingcartrequest "oriental-systems/internal/http/request/shopping_cart"
	paymentshoppingcartrequest "oriental-systems/internal/http/request/shopping_cart/payment"
	"oriental-systems/internal/logger"
	shoppingcartmodel "oriental-systems/models/shopping_cart"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Vai retornar
// ID - c.id,
// Discount - c.discount,
// SubTotal - c.sub_total,
// Total - c.total,
// Status - c.status,
// Items - COALESCE(i.items, '[]'::jsonb) AS items
var shoppingCartWithItemsOnUpdateSQL = `
WITH updated_cart AS (
	UPDATE 
		shopping_cart
	SET 
		sub_total = $2, 
		total = $3
	WHERE 
		id = $1
	RETURNING 
		id,
		user_id,
		freight,
		discount, 
		sub_total, 
		total, 
		status,
		created_at,
		updated_at
), shopping_cart_items_data AS (
	SELECT
		jsonb_agg(
			jsonb_build_object(
				'id', id,
				'shopping_cart_id', shopping_cart_id,
				'product_id', product_id,
				'price', price,
				'amount', amount,
				'freight', freight,
				'discount', discount,
				'sub_total', sub_total,
				'total', total,
				'status', status,
				'created_at', created_at,
				'updated_at', updated_at
			)
			ORDER BY id
		) AS items
	FROM shopping_cart_items
	WHERE shopping_cart_id = $1
	GROUP BY shopping_cart_id
)
SELECT 
	c.id,
	c.user_id,
	c.freight,
	c.discount, 
	c.sub_total, 
	c.total, 
	c.status,
	c.created_at,
	c.updated_at,
	COALESCE(i.items, '[]'::jsonb) AS items
FROM updated_cart c
LEFT JOIN shopping_cart_items_data AS i
	ON i.shopping_cart_id = c.id;
`

// Vai retornar
// ID - c.id,
// Discount - c.discount,
// SubTotal - c.sub_total,
// Total - c.total,
// Status - c.status,
// Items - COALESCE(i.items, '[]'::jsonb) AS items
var shoppingCartWithItemsSQL = `
WITH shopping_cart_data AS (
	SELECT
		id,
		user_id,
		freight,
		discount, 
		sub_total, 
		total, 
		status,
		created_at,
		updated_at,
	FROM shopping_cart
	WHERE id = $1
	FOR UPDATE
), shopping_cart_items_data AS (
	SELECT
		shopping_cart_id,
		jsonb_agg(
			jsonb_build_object(
				'id', id,
				'shopping_cart_id', shopping_cart_id,
				'product_id', product_id,
				'price', price,
				'amount', amount,
				'freight', freight,
				'discount', discount,
				'sub_total', sub_total,
				'total', total,
				'status', status,
				'created_at', created_at,
				'updated_at', updated_at
			)
			ORDER BY id
		) AS items
	FROM shopping_cart_items
	WHERE shopping_cart_id = $1
	GROUP BY shopping_cart_id
)

SELECT
	c.id,
	c.user_id,
	c.freight,
	c.discount, 
	c.sub_total, 
	c.total, 
	c.status,
	c.created_at,
	c.updated_at,
	COALESCE(i.items, '[]'::jsonb) AS items
FROM shopping_cart_data AS c
LEFT JOIN shopping_cart_items_data AS i
	ON i.shopping_cart_id = c.id
`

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
			INSERT INTO shopping_cart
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

/*
func (p *ShoppingCartRepository) Update(
	ctx context.Context,
	payload shoppingcartrequest.ShoppingCartRequest,
	shoppingCartID int,
) (shoppingCart shoppingcartmodel.ShoppingCartModel, err error) {
	err = p.db.QueryRow(
		ctx,
		`
		WITH updated_cart AS (
			UPDATE
				shopping_cart
			SET
				sub_total = $2,
				total = $3
			WHERE
				id = $1
			RETURNING
				id,
				user_id,
				freight,
				discount,
				sub_total,
				total,
				status,
				created_at,
				updated_at
		), shopping_cart_items_data AS (
			SELECT
				jsonb_agg(
					jsonb_build_object(
						'id', id,
						'shopping_cart_id', shopping_cart_id,
						'product_id', product_id,
						'price', price,
						'amount', amount,
						'freight', freight,
						'discount', discount,
						'sub_total', sub_total,
						'total', total,
						'status', status,
						'created_at', created_at,
						'updated_at', updated_at
					)
					ORDER BY id
				) AS items
			FROM shopping_cart_items
			WHERE shopping_cart_id = $1
			GROUP BY shopping_cart_id
		)
		SELECT
			c.id,
			c.user_id,
			c.freight,
			c.discount,
			c.sub_total,
			c.total,
			c.status,
			c.created_at,
			c.updated_at,
			COALESCE(i.items, '[]'::jsonb) AS items
		FROM updated_cart c
		LEFT JOIN shopping_cart_items_data AS i
			ON i.shopping_cart_id = c.id;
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
*/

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

func (p *ShoppingCartRepository) UpdateTotals(ctx context.Context, tx pgx.Tx, shoppingCartID int, cartSubTotal, cartTotal float64) (shoppingcartmodel.ShoppingCartModel, error) {
	var shoppingCart shoppingcartmodel.ShoppingCartModel

	if err := tx.QueryRow(
		ctx,
		shoppingCartWithItemsOnUpdateSQL,
		shoppingCartID,
		cartSubTotal,
		cartTotal,
	).Scan(
		&shoppingCart.ID,
		&shoppingCart.Discount,
		&shoppingCart.SubTotal,
		&shoppingCart.Total,
		&shoppingCart.CreatedAt,
		&shoppingCart.UpdatedAt,
	); err != nil {
		return shoppingcartmodel.ShoppingCartModel{}, err
	}

	return shoppingcartmodel.ShoppingCartModel{}, nil
}

func (p *ShoppingCartRepository) FindById(ctx context.Context, shoppingCartID int) (*shoppingcartmodel.ShoppingCartModel, error)

func (p *ShoppingCartRepository) FindForUpdate(ctx context.Context, tx pgx.Tx, shoppingCartID int) (shoppingcartmodel.ShoppingCartModel, error) {

	var shoppingCart shoppingcartmodel.ShoppingCartModel
	err := tx.QueryRow(
		ctx,
		shoppingCartWithItemsSQL,
		shoppingCartID,
	).Scan(
		&shoppingCart.ID,
		&shoppingCart.Discount,
		&shoppingCart.SubTotal,
		&shoppingCart.Total,
		&shoppingCart.Status,
		&shoppingCart.Items,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			logger.Error("O registro não foi localizado:", err)
			return shoppingcartmodel.ShoppingCartModel{}, apperrors.ErrNotFound
		}

		return shoppingcartmodel.ShoppingCartModel{}, err
	}

	return shoppingCart, nil
}

func (p *ShoppingCartRepository) PayShoppingCart(ctx context.Context, tx pgx.Tx, payload paymentshoppingcartrequest.PaymentShoppingCartRequest) (shoppingcartmodel.ShoppingCartModel, error) {
	var shoppingCart shoppingcartmodel.ShoppingCartModel

	_, err := tx.Exec(
		ctx,
		`
			UPDATE
				shopping_cart
			SET
				status = $2,
				updated_at = now()
			WHERE
				id = $1
		`,
		payload.ShoppingCartID,
		shoppingcartmodel.Paid,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return shoppingcartmodel.ShoppingCartModel{}, apperrors.ErrNotFound
	}

	if err != nil {
		logger.Error("Erro ao alterar ao pagar o carrinho:", err)
		return shoppingcartmodel.ShoppingCartModel{}, err
	}

	_, err = tx.Exec(
		ctx,
		`
			UPDATE
				shopping_cart_items
			SET
				status = $2,
				updated_at = now()
			WHERE
				shopping_cart_id = $1
		`,
		payload.ShoppingCartID,
		shoppingcartmodel.Paid,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return shoppingcartmodel.ShoppingCartModel{}, apperrors.ErrNotFound
	}

	if err != nil {
		logger.Error("Erro ao alterar os items do carrinho:", err)
		return shoppingcartmodel.ShoppingCartModel{}, err
	}

	return shoppingCart, nil
}

func (s *ShoppingCartRepository) TransformOrder(ctx context.Context, tx pgx.Tx, shoppingCartID int, payload shoppingcartrequest.ShoppingCartRequest) (orderID int, err error) {
	if err := tx.QueryRow(
		ctx,
		`
			INSERT INTO orders(shopping_cart_id, discount, freight, sub_total, total)
			VALUES($1, $2, $3, $4, $5)
			RETURNING
				id
		`,
		shoppingCartID,
		payload.Discount,
		payload.Freight,
		payload.SubTotal,
		payload.Total,
	).Scan(
		&orderID,
	); err != nil {
		return 0, err
	}

	return orderID, err
}
