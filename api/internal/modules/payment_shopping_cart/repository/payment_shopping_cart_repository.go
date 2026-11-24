package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
)

func Create(ctx context.Context, tx pgx.Tx, orderID, paymentFormID int, amountPaid float64) error {
	if _, err := tx.Exec(
		ctx,
		`
			INSERT INTO payment_history(order_id, payment_form_id, amount_paid)
			VALUES ($1, $2, $3)
		`,
		orderID,
		paymentFormID,
		amountPaid,
	); err != nil {
		return err
	}

	return nil
}
