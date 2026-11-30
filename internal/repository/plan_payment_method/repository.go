package plan_payment_method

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

type PlanPaymentMethodRepository interface {
	Create(
		ctx context.Context,
		planID uuid.UUID,
		paymentMethodID uuid.UUID,
		price decimal.Decimal,
		currency string,
		isActive bool,
	) (uuid.UUID, error)
	Get(ctx context.Context, ID uuid.UUID) (PlanPaymentMethod, error)
	GetForPlan(ctx context.Context, planID uuid.UUID) ([]PlanPaymentMethod, error)
	ChangePrice(ctx context.Context, ID uuid.UUID, newPrice decimal.Decimal) error
	ChangeCurrency(ctx context.Context, ID uuid.UUID, newCurrency string) error
	ChangeActive(ctx context.Context, ID uuid.UUID, isActive bool) error
	Delete(ctx context.Context, ID uuid.UUID) error
}

type planPaymentMethodRepository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) PlanPaymentMethodRepository {
	return &planPaymentMethodRepository{
		pool: pool,
	}
}

func (r *planPaymentMethodRepository) Create(ctx context.Context, planID uuid.UUID, paymentMethodID uuid.UUID, price decimal.Decimal, currency string, isActive bool) (uuid.UUID, error) {
	sql := `INSERT INTO plan_payment_methods (plan_id, payment_method_id, price, currency, is_active)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id;`

	var id uuid.UUID
	err := r.pool.QueryRow(
		ctx,
		sql,
		planID,
		paymentMethodID,
		price,
		currency,
		isActive,
	).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors2.As(err, &pgErr) &&
			pgErr.Code == "23503" &&
			pgErr.ConstraintName == "plan_payment_methods_plan_id_fkey" {
			return uuid.Nil(), errors.ErrLinkingPlan
		}

		if errors2.As(err, &pgErr) &&
			pgErr.Code == "23503" &&
			pgErr.ConstraintName == "plan_payment_methods_payment_method_id_fkey" {
			return uuid.Nil(), errors.ErrLinkingPaymentMethod
		}

		if errors2.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "plan_payment_methods_plan_id_payment_method_id_key" {
			return uuid.Nil(), errors.ErrPlanPaymentMethodAlreadyExists
		}

		return uuid.Nil(), fmt.Errorf("create plan payment method: %w", err)
	}

	return id, nil
}

func (r *planPaymentMethodRepository) Get(ctx context.Context, ID uuid.UUID) (PlanPaymentMethod, error) {
	sql := `SELECT id, plan_id, payment_method_id, price, currency, is_active, created_at, updated_at
			FROM plan_payment_methods
			WHERE id = $1;`

	var ppm PlanPaymentMethod
	err := r.pool.QueryRow(ctx, sql, ID).Scan(
		&ppm.ID,
		&ppm.PlanID,
		&ppm.PaymentMethodID,
		&ppm.Price,
		&ppm.Currency,
		&ppm.IsActive,
		&ppm.CreatedAt,
		&ppm.UpdatedAt,
	)

	if err != nil {
		if errors2.Is(err, pgx.ErrNoRows) {
			return PlanPaymentMethod{}, errors.ErrPlanPaymentMethodNotFound
		}
		return PlanPaymentMethod{}, fmt.Errorf("get plan payment method by ID: %w", err)
	}

	return ppm, nil
}

func (r *planPaymentMethodRepository) GetForPlan(ctx context.Context, planID uuid.UUID) ([]PlanPaymentMethod, error) {
	sql := `SELECT id, plan_id, payment_method_id, price, currency, is_active, created_at, updated_at
			FROM plan_payment_methods
			WHERE plan_id = $1
			ORDER BY price ASC, currency ASC, is_active DESC;`

	ppms := make([]PlanPaymentMethod, 0)
	rows, err := r.pool.Query(ctx, sql, planID)
	if err != nil {
		return nil, fmt.Errorf("get plan payment methods: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var ppm PlanPaymentMethod
		err = rows.Scan(
			&ppm.ID,
			&ppm.PlanID,
			&ppm.PaymentMethodID,
			&ppm.Price,
			&ppm.Currency,
			&ppm.IsActive,
			&ppm.CreatedAt,
			&ppm.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("get plan payment methods: %w", err)
		}

		ppms = append(ppms, ppm)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get plan payment methods: %w", err)
	}

	return ppms, nil
}

func (r *planPaymentMethodRepository) ChangePrice(ctx context.Context, ID uuid.UUID, newPrice decimal.Decimal) error {
	sql := `UPDATE plan_payment_methods
			SET price = $1, updated_at = now()
			WHERE id = $2;`

	tag, err := r.pool.Exec(ctx, sql, newPrice, ID)
	if err != nil {
		return fmt.Errorf("change plan payment method price: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrPlanPaymentMethodNotFound
	}

	return nil
}

func (r *planPaymentMethodRepository) ChangeCurrency(ctx context.Context, ID uuid.UUID, newCurrency string) error {
	sql := `UPDATE plan_payment_methods
			SET currency = $1, updated_at = now()
			WHERE id = $2;`

	tag, err := r.pool.Exec(ctx, sql, newCurrency, ID)
	if err != nil {
		return fmt.Errorf("change plan payment method currency: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrPlanPaymentMethodNotFound
	}

	return nil
}

func (r *planPaymentMethodRepository) ChangeActive(ctx context.Context, ID uuid.UUID, isActive bool) error {
	sql := `UPDATE plan_payment_methods
			SET is_active = $1, updated_at = now()
			WHERE id = $2;`

	tag, err := r.pool.Exec(ctx, sql, isActive, ID)
	if err != nil {
		return fmt.Errorf("change plan payment method active: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrPlanPaymentMethodNotFound
	}

	return nil
}

func (r *planPaymentMethodRepository) Delete(ctx context.Context, ID uuid.UUID) error {
	sql := `DELETE FROM plan_payment_methods
			WHERE id = $1;`

	tag, err := r.pool.Exec(ctx, sql, ID)
	if err != nil {
		return fmt.Errorf("delete plan payment method: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrPlanPaymentMethodNotFound
	}

	return nil
}
