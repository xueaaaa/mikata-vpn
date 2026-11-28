package payment_method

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

type PaymentMethodRepository interface {
	Create(ctx context.Context, providerID uuid.UUID, code string, name string) (uuid.UUID, error)
	Get(ctx context.Context, providerID uuid.UUID) (PaymentMethod, error)
	ChangeName(ctx context.Context, providerID uuid.UUID, newName string) error
	ChangeActive(ctx context.Context, providerID uuid.UUID, isActive bool) error
	Delete(ctx context.Context, providerID uuid.UUID) error
}

type paymentMethodRepository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) PaymentMethodRepository {
	return &paymentMethodRepository{
		pool: pool,
	}
}

func (r *paymentMethodRepository) Create(ctx context.Context, providerID uuid.UUID, code string, name string) (uuid.UUID, error) {
	sql := `INSERT INTO payment_methods (provider_id, code, name)
			VALUES ($1, $2, $3)
			RETURNING id;`

	var id uuid.UUID
	err := r.pool.QueryRow(ctx, sql, providerID, code, name).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors2.As(err, &pgErr) &&
			pgErr.Code == "23503" &&
			pgErr.ConstraintName == "payment_methods_provider_id_fkey" {
			return uuid.Nil(), errors.ErrLinkingPaymentMethod
		}

		if errors2.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "payment_methods_provider_id_code_key" {
			return uuid.Nil(), errors.ErrPaymentMethodAlreadyExists
		}

		return uuid.Nil(), fmt.Errorf("create payment method: %w", err)
	}

	return id, nil
}

func (r *paymentMethodRepository) Get(ctx context.Context, providerID uuid.UUID) (PaymentMethod, error) {
	sql := `SELECT (id, provider_id, code, name, is_active, created_at, updated_at)
			FROM payment_methods
			WHERE provider_id = $1;`

	var pm PaymentMethod
	err := r.pool.QueryRow(ctx, sql, providerID).Scan(
		&pm.ID,
		&pm.ProviderID,
		&pm.Code,
		&pm.Name,
		&pm.IsActive,
		&pm.CreatedAt,
		&pm.UpdatedAt,
	)
	if err != nil {
		if errors2.Is(err, pgx.ErrNoRows) {
			return PaymentMethod{}, errors.ErrPaymentMethodNotFound
		}
		return PaymentMethod{}, fmt.Errorf("get payment method: %w", err)
	}

	return pm, nil
}

func (r *paymentMethodRepository) ChangeName(ctx context.Context, providerID uuid.UUID, newName string) error {
	sql := `UPDATE payment_methods
			SET name = $1, updated_at = now()
			WHERE provider_id = $2;`

	tag, err := r.pool.Exec(ctx, sql, newName, providerID)
	if err != nil {
		return fmt.Errorf("change payment method name: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrPaymentMethodNotFound
	}

	return nil
}

func (r *paymentMethodRepository) ChangeActive(ctx context.Context, providerID uuid.UUID, isActive bool) error {
	sql := `UPDATE payment_methods
			SET is_active = $1, updated_at = now()
			WHERE provider_id = $2;`

	tag, err := r.pool.Exec(ctx, sql, isActive, providerID)
	if err != nil {
		return fmt.Errorf("change payment method active status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrPaymentMethodNotFound
	}

	return nil
}

func (r *paymentMethodRepository) Delete(ctx context.Context, providerID uuid.UUID) error {
	sql := `DELETE FROM payment_methods
			WHERE provider_id = $1;`

	tag, err := r.pool.Exec(ctx, sql, providerID)
	if err != nil {
		return fmt.Errorf("delete payment method: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrPaymentMethodNotFound
	}

	return nil
}
