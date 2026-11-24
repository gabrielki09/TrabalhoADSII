package shoppingcartitemrepository

import (
	"context"
	"errors"
	"oriental-systems/internal/apperrors"
	"oriental-systems/internal/logger"
	shoppingcartmodel "oriental-systems/models/shopping_cart"

	"github.com/jackc/pgx/v5"
)

func UpdateItem(ctx context.Context, tx pgx.Tx, shoppingCartID int) error {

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
