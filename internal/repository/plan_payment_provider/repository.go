package plan_payment_provider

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

type PlanPaymentProviderRepository interface {
	Create(
		ctx context.Context,
		planID uuid.UUID,
		paymentProviderID uuid.UUID,
		price decimal.Decimal,
		currency string,
		isActive bool,
	) (uuid.UUID, error)
	Get(ctx context.Context, ID uuid.UUID) (PlanPaymentProvider, error)
	GetForPlan(ctx context.Context, planID uuid.UUID) ([]PlanPaymentProvider, error)
	ChangePrice(ctx context.Context, ID uuid.UUID, newPrice decimal.Decimal) error
	ChangeCurrency(ctx context.Context, ID uuid.UUID, newCurrency string) error
	ChangeActive(ctx context.Context, ID uuid.UUID, isActive bool) error
	Delete(ctx context.Context, ID uuid.UUID) error
}

type planPaymentProviderRepository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) PlanPaymentProviderRepository {
	return &planPaymentProviderRepository{
		pool: pool,
	}
}

func (r *planPaymentProviderRepository) Create(ctx context.Context, planID uuid.UUID, paymentProviderID uuid.UUID, price decimal.Decimal, currency string, isActive bool) (uuid.UUID, error) {
	sql := `INSERT INTO plan_payment_providers (plan_id, payment_provider_id, price, currency, is_active)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id;`

	var id uuid.UUID
	err := r.pool.QueryRow(
		ctx,
		sql,
		planID,
		paymentProviderID,
		price,
		currency,
		isActive,
	).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors2.As(err, &pgErr) &&
			pgErr.Code == "23503" &&
			pgErr.ConstraintName == "plan_payment_providers_plan_id_fkey" {
			return uuid.Nil(), errors.ErrLinkingPlan
		}

		if errors2.As(err, &pgErr) &&
			pgErr.Code == "23503" &&
			pgErr.ConstraintName == "plan_payment_providers_payment_provider_id_fkey" {
			return uuid.Nil(), errors.ErrLinkingPaymentProvider
		}

		if errors2.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "plan_payment_providers_plan_id_payment_provider_id_key" {
			return uuid.Nil(), errors.ErrPlanPaymentProviderAlreadyExists
		}

		return uuid.Nil(), fmt.Errorf("create plan payment provider: %w", err)
	}

	return id, nil
}

func (r *planPaymentProviderRepository) Get(ctx context.Context, ID uuid.UUID) (PlanPaymentProvider, error) {
	sql := `SELECT id, plan_id, payment_provider_id, price, currency, is_active, created_at, updated_at
			FROM plan_payment_providers
			WHERE id = $1;`

	var ppp PlanPaymentProvider
	err := r.pool.QueryRow(ctx, sql, ID).Scan(
		&ppp.ID,
		&ppp.PlanID,
		&ppp.PaymentProviderID,
		&ppp.Price,
		&ppp.Currency,
		&ppp.IsActive,
		&ppp.CreatedAt,
		&ppp.UpdatedAt,
	)

	if err != nil {
		if errors2.Is(err, pgx.ErrNoRows) {
			return PlanPaymentProvider{}, errors.ErrPlanPaymentProviderNotFound
		}
		return PlanPaymentProvider{}, fmt.Errorf("get plan payment provider by ID: %w", err)
	}

	return ppp, nil
}

func (r *planPaymentProviderRepository) GetForPlan(ctx context.Context, planID uuid.UUID) ([]PlanPaymentProvider, error) {
	sql := `SELECT id, plan_id, payment_provider_id, price, currency, is_active, created_at, updated_at
			FROM plan_payment_providers
			WHERE plan_id = $1
			ORDER BY price ASC, currency ASC, is_active DESC;`

	ppps := make([]PlanPaymentProvider, 0)
	rows, err := r.pool.Query(ctx, sql, planID)
	if err != nil {
		return nil, fmt.Errorf("get plan payment providers: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var ppp PlanPaymentProvider
		err = rows.Scan(
			&ppp.ID,
			&ppp.PlanID,
			&ppp.PaymentProviderID,
			&ppp.Price,
			&ppp.Currency,
			&ppp.IsActive,
			&ppp.CreatedAt,
			&ppp.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("get plan payment providers: %w", err)
		}

		ppps = append(ppps, ppp)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get plan payment providers: %w", err)
	}

	return ppps, nil
}

func (r *planPaymentProviderRepository) ChangePrice(ctx context.Context, ID uuid.UUID, newPrice decimal.Decimal) error {
	sql := `UPDATE plan_payment_providers
			SET price = $1, updated_at = now()
			WHERE id = $2;`

	tag, err := r.pool.Exec(ctx, sql, newPrice, ID)
	if err != nil {
		return fmt.Errorf("change plan payment provider price: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrPlanPaymentProviderNotFound
	}

	return nil
}

func (r *planPaymentProviderRepository) ChangeCurrency(ctx context.Context, ID uuid.UUID, newCurrency string) error {
	sql := `UPDATE plan_payment_providers
			SET currency = $1, updated_at = now()
			WHERE id = $2;`

	tag, err := r.pool.Exec(ctx, sql, newCurrency, ID)
	if err != nil {
		return fmt.Errorf("change plan payment provider currency: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrPlanPaymentProviderNotFound
	}

	return nil
}

func (r *planPaymentProviderRepository) ChangeActive(ctx context.Context, ID uuid.UUID, isActive bool) error {
	sql := `UPDATE plan_payment_providers
			SET is_active = $1, updated_at = now()
			WHERE id = $2;`

	tag, err := r.pool.Exec(ctx, sql, isActive, ID)
	if err != nil {
		return fmt.Errorf("change plan payment provider active: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrPlanPaymentProviderNotFound
	}

	return nil
}

func (r *planPaymentProviderRepository) Delete(ctx context.Context, ID uuid.UUID) error {
	sql := `DELETE FROM plan_payment_providers
			WHERE id = $1;`

	tag, err := r.pool.Exec(ctx, sql, ID)
	if err != nil {
		return fmt.Errorf("delete plan payment provider: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrPlanPaymentProviderNotFound
	}

	return nil
}
