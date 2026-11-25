package payment_provider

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

type PaymentProviderRepository interface {
	Create(ctx context.Context, code string, name string, isActive bool) (uuid.UUID, error)
	Get(ctx context.Context, code string) (PaymentProvider, error)
	ChangeName(ctx context.Context, code string, newName string) error
	ChangeActive(ctx context.Context, code string, isActive bool) error
	Delete(ctx context.Context, code string) error
}

type paymentProviderRepository struct {
	pool *pgxpool.Pool
}

func NewPaymentProviderRepository(pool *pgxpool.Pool) PaymentProviderRepository {
	return &paymentProviderRepository{
		pool: pool,
	}
}

func (p *paymentProviderRepository) Create(ctx context.Context, code string, name string, isActive bool) (uuid.UUID, error) {
	sql := `INSERT INTO payment_providers (code, name, is_active)
			VALUES ($1, $2, $3)
			RETURNING id;`

	var id uuid.UUID
	err := p.pool.QueryRow(ctx, sql, code, name, isActive).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors2.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "payment_providers_code_key" {
			return uuid.Nil(), errors.ErrPaymentProviderAlreadyExists
		}

		return uuid.Nil(), fmt.Errorf("create payment provider: %w", err)
	}

	return id, nil
}

func (p *paymentProviderRepository) Get(ctx context.Context, code string) (PaymentProvider, error) {
	sql := `SELECT id, code, name, is_active, created_at, updated_at
			FROM payment_providers
			WHERE code = $1;`

	var pp PaymentProvider
	err := p.pool.QueryRow(ctx, sql, code).Scan(
		&pp.ID,
		&pp.Code,
		&pp.Name,
		&pp.IsActive,
		&pp.CreatedAt,
		&pp.UpdatedAt,
	)
	if err != nil {
		if errors2.Is(err, pgx.ErrNoRows) {
			return PaymentProvider{}, errors.ErrPaymentProviderNotFound
		}

		return PaymentProvider{}, err
	}

	return pp, nil
}

func (p *paymentProviderRepository) ChangeName(ctx context.Context, code string, newName string) error {
	sql := `UPDATE payment_providers
			SET name = $1, updated_at = now()
			WHERE code = $2;`

	tag, err := p.pool.Exec(ctx, sql, newName, code)
	if err != nil {
		return fmt.Errorf("change payment provider name: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrPaymentProviderNotFound
	}

	return nil
}

func (p *paymentProviderRepository) ChangeActive(ctx context.Context, code string, isActive bool) error {
	sql := `UPDATE payment_providers
			SET is_active = $1, updated_at = now()
			WHERE code = $2;`

	tag, err := p.pool.Exec(ctx, sql, isActive, code)
	if err != nil {
		return fmt.Errorf("change payment provider active status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrPaymentProviderNotFound
	}

	return nil
}

func (p *paymentProviderRepository) Delete(ctx context.Context, code string) error {
	sql := `DELETE FROM payment_providers
			WHERE code = $1;`

	tag, err := p.pool.Exec(ctx, sql, &code)
	if err != nil {
		return fmt.Errorf("delete payment provider: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrPaymentProviderNotFound
	}

	return nil
}
