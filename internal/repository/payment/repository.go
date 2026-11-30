package payment

import (
	"context"
	errors2 "errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
	"github.com/xueaaaa/mikata-vpn/internal/errors"
)

type PaymentRepository interface {
	Create(
		ctx context.Context,
		orderID uuid.UUID,
		paymentMethodID uuid.UUID,
		externalPaymentID *string,
		price decimal.Decimal,
		currency string,
	) (uuid.UUID, error)
	Get(ctx context.Context, ID uuid.UUID) (Payment, error)
	GetForOrder(ctx context.Context, orderID uuid.UUID) ([]Payment, error)
}

type paymentRepository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) PaymentRepository {
	return &paymentRepository{
		pool: pool,
	}
}

func (r *paymentRepository) Create(
	ctx context.Context,
	orderID uuid.UUID,
	paymentMethodID uuid.UUID,
	externalPaymentID *string,
	price decimal.Decimal,
	currency string,
) (uuid.UUID, error) {
	sql := `INSERT INTO payments (order_id, payment_method_id, external_payment_id, price, currency)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id;`

	var id uuid.UUID
	err := r.pool.QueryRow(ctx, sql, orderID, paymentMethodID, externalPaymentID, price, currency).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors2.As(err, &pgErr) {
			switch {
			case pgErr.Code == "23503" && pgErr.ConstraintName == "payments_order_id_fkey":
				return uuid.Nil(), errors.ErrOrderNotFound
			case pgErr.Code == "23503" && pgErr.ConstraintName == "payments_payment_method_id_fkey":
				return uuid.Nil(), errors.ErrLinkingPaymentMethod
			case pgErr.Code == "23514" && pgErr.ConstraintName == "payments_price_check":
				return uuid.Nil(), errors.ErrInvalidPrice
			}
		}

		return uuid.Nil(), fmt.Errorf("create payment: %w", err)
	}

	return id, nil
}

const selectPayment = `SELECT id, order_id, payment_method_id, external_payment_id, price, currency,
			status, created_at, updated_at, paid_at
			FROM payments`

func (r *paymentRepository) Get(ctx context.Context, ID uuid.UUID) (Payment, error) {
	sql := selectPayment + ` WHERE id = $1;`

	payment, err := scanPayment(r.pool.QueryRow(ctx, sql, ID))
	if err != nil {
		if errors2.Is(err, pgx.ErrNoRows) {
			return Payment{}, errors.ErrPaymentNotFound
		}
		return Payment{}, fmt.Errorf("get payment by ID: %w", err)
	}

	return payment, nil
}

func (r *paymentRepository) GetForOrder(ctx context.Context, orderID uuid.UUID) ([]Payment, error) {
	sql := selectPayment + ` WHERE order_id = $1
			ORDER BY created_at DESC, id DESC;`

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

func scanPayment(row pgx.Row) (Payment, error) {
	var payment Payment
	err := row.Scan(
		&payment.ID,
		&payment.OrderID,
		&payment.PaymentMethodID,
		&payment.ExternalPaymentID,
		&payment.Price,
		&payment.Currency,
		&payment.Status,
		&payment.CreatedAt,
		&payment.UpdatedAt,
		&payment.PaidAt,
	)
	return payment, err
}
