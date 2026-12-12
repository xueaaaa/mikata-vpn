package payment

import (
	"context"
	errors2 "errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xueaaaa/mikata-vpn/internal/errors"
)

type PaymentRepository interface {
	Create(ctx context.Context, orderID uuid.UUID, userID uuid.UUID) (uuid.UUID, error)
	Get(ctx context.Context, ID uuid.UUID) (Payment, error)
	GetByExternalPaymentID(ctx context.Context, externalPaymentID string) (Payment, error)
	GetForOrder(ctx context.Context, orderID uuid.UUID) ([]Payment, error)
	ChangeExternalPaymentID(ctx context.Context, ID uuid.UUID, newExternalPaymentID string, newPaymentURL string) error
	ChangeStatus(ctx context.Context, externalPaymentID string, newStatus int) error
}

type paymentRepository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) PaymentRepository {
	return &paymentRepository{
		pool: pool,
	}
}

func (r *paymentRepository) Create(ctx context.Context, orderID uuid.UUID, userID uuid.UUID) (uuid.UUID, error) {
	sql := `INSERT INTO payments (order_id, price, currency)
			SELECT o.id, o.price, o.currency
			FROM orders o
			WHERE o.id = $1 AND o.user_id = $2 AND o.status = 0
			ON CONFLICT (order_id) WHERE status = 0
			DO UPDATE SET order_id = EXCLUDED.order_id
			RETURNING id;`

	var id uuid.UUID
	err := r.pool.QueryRow(ctx, sql, orderID, userID).Scan(&id)
	if err != nil {
		if errors2.Is(err, pgx.ErrNoRows) {
			return uuid.Nil(), errors.ErrOrderNotFound
		}

		var pgErr *pgconn.PgError
		if errors2.As(err, &pgErr) {
			switch {
			case pgErr.Code == "23503" && pgErr.ConstraintName == "payments_order_id_fkey":
				return uuid.Nil(), errors.ErrOrderNotFound
			case pgErr.Code == "23514" && pgErr.ConstraintName == "payments_price_check":
				return uuid.Nil(), errors.ErrInvalidPrice
			}
		}

		return uuid.Nil(), fmt.Errorf("create payment: %w", err)
	}

	return id, nil
}

const selectPayment = `SELECT p.id, p.order_id, pp.code, p.external_payment_id, p.payment_url, p.price, p.currency,
			p.status, p.created_at, p.updated_at, p.paid_at
			FROM payments p
			JOIN orders o ON o.id = p.order_id
			JOIN payment_providers pp ON pp.id = o.payment_provider_id`

func (r *paymentRepository) Get(ctx context.Context, ID uuid.UUID) (Payment, error) {
	sql := selectPayment + ` WHERE p.id = $1;`

	payment, err := scanPayment(r.pool.QueryRow(ctx, sql, ID))
	if err != nil {
		if errors2.Is(err, pgx.ErrNoRows) {
			return Payment{}, errors.ErrPaymentNotFound
		}
		return Payment{}, fmt.Errorf("get payment by ID: %w", err)
	}

	return payment, nil
}

func (r *paymentRepository) GetByExternalPaymentID(ctx context.Context, externalPaymentID string) (Payment, error) {
	sql := selectPayment + ` WHERE p.external_payment_id = $1;`

	payment, err := scanPayment(r.pool.QueryRow(ctx, sql, externalPaymentID))
	if err != nil {
		if errors2.Is(err, pgx.ErrNoRows) {
			return Payment{}, errors.ErrPaymentNotFound
		}
		return Payment{}, fmt.Errorf("get payment by external payment ID: %w", err)
	}

	return payment, nil
}

func (r *paymentRepository) GetForOrder(ctx context.Context, orderID uuid.UUID) ([]Payment, error) {
	sql := selectPayment + ` WHERE order_id = $1
			ORDER BY p.created_at DESC, p.id DESC;`

	rows, err := r.pool.Query(ctx, sql, orderID)
	if err != nil {
		return nil, fmt.Errorf("get payments for order: %w", err)
	}
	defer rows.Close()

	payments := make([]Payment, 0)
	for rows.Next() {
		payment, err := scanPayment(rows)
		if err != nil {
			return nil, fmt.Errorf("get payments for order: %w", err)
		}

		payments = append(payments, payment)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get payments for order: %w", err)
	}

	return payments, nil
}

func (r *paymentRepository) ChangeExternalPaymentID(
	ctx context.Context,
	ID uuid.UUID,
	newExternalPaymentID string,
	newPaymentURL string,
) error {
	sql := `UPDATE payments
			SET external_payment_id = $1, payment_url = $2
			WHERE id = $3;`

	tag, err := r.pool.Exec(ctx, sql, newExternalPaymentID, newPaymentURL, ID)
	if err != nil {
		return fmt.Errorf("change external payment id: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrPaymentNotFound
	}

	return nil
}

func (r *paymentRepository) ChangeStatus(
	ctx context.Context,
	externalPaymentID string,
	newStatus int,
) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin payment status update: %w", err)
	}
	defer tx.Rollback(ctx)

	paymentSQL := `UPDATE payments
		SET status = $1,
		    paid_at = CASE
		        WHEN $1 = 1 THEN COALESCE(paid_at, now())
		        ELSE paid_at
		    END
		WHERE external_payment_id = $2;`

	tag, err := tx.Exec(ctx, paymentSQL, newStatus, externalPaymentID)
	if err != nil {
		return fmt.Errorf("change payment status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrPaymentNotFound
	}

	if newStatus == 1 {
		orderSQL := `UPDATE orders AS o
			SET status = 1,
			    paid_at = COALESCE(o.paid_at, now())
			FROM payments AS p
			WHERE p.external_payment_id = $1
			  AND o.id = p.order_id
			  AND o.status = 0;`

		if _, err := tx.Exec(ctx, orderSQL, externalPaymentID); err != nil {
			return fmt.Errorf("mark order as paid: %w", err)
		}
	}

	return tx.Commit(ctx)
}

func scanPayment(row pgx.Row) (Payment, error) {
	var payment Payment
	err := row.Scan(
		&payment.ID,
		&payment.OrderID,
		&payment.PaymentProviderCode,
		&payment.ExternalPaymentID,
		&payment.PaymentURL,
		&payment.Price,
		&payment.Currency,
		&payment.Status,
		&payment.CreatedAt,
		&payment.UpdatedAt,
		&payment.PaidAt,
	)
	return payment, err
}
