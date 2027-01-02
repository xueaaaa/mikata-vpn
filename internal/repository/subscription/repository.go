package subscription

import (
	"context"
	errors2 "errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xueaaaa/mikata-vpn/internal/errors"
)

type SubscriptionRepository interface {
	Create(
		ctx context.Context,
		orderID uuid.UUID,
		remnawaveID int,
		subscriptionURL string,
		expiresAt time.Time,
	) (uuid.UUID, error)
	CreateTrial(
		ctx context.Context,
		userID uuid.UUID,
		planID uuid.UUID,
		remnawaveID int,
		subscriptionURL string,
		expiresAt time.Time,
	) (uuid.UUID, error)
	Get(ctx context.Context, subscriptionID uuid.UUID) (Subscription, error)
	GetAll(ctx context.Context) ([]Subscription, error)
	GetForUser(ctx context.Context, userID uuid.UUID) ([]Subscription, error)
	GetByOrder(ctx context.Context, orderID uuid.UUID) (Subscription, error)
	Renew(ctx context.Context, orderID uuid.UUID) (time.Time, error)
}

type subscriptionRepository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) SubscriptionRepository {
	return &subscriptionRepository{
		pool: pool,
	}
}

func (r *subscriptionRepository) Create(
	ctx context.Context,
	orderID uuid.UUID,
	remnawaveID int,
	subscriptionURL string,
	expiresAt time.Time,
) (uuid.UUID, error) {
	sql := `INSERT INTO subscriptions (user_id, plan_id, remnawave_id, subscription_url, expires_at)
			SELECT user_id, plan_id, $2, $3, $4
			FROM orders
			WHERE id = $1
			  AND status = 1
			  AND paid_at IS NOT NULL
			  AND subscription_id IS NULL
			  AND subscription_applied_at IS NULL
			RETURNING id;`

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return uuid.Nil(), fmt.Errorf("create subscription: %w", err)
	}
	defer tx.Rollback(ctx)

	var subID uuid.UUID
	err = tx.QueryRow(
		ctx,
		sql,
		orderID,
		remnawaveID,
		subscriptionURL,
		expiresAt,
	).Scan(&subID)
	if err != nil {
		if errors2.Is(err, pgx.ErrNoRows) {
			return uuid.Nil(), errors.ErrOrderNotApplicable
		}

		var pgErr *pgconn.PgError
		if errors2.As(err, &pgErr) {
			switch {
			case pgErr.Code == "23505" &&
				pgErr.ConstraintName == "subscriptions_remnawave_id_key":
				return uuid.Nil(), errors.ErrSubscriptionAlreadyExists
			}
		}

		return uuid.Nil(), fmt.Errorf("create subscription: %w", err)
	}

	sql = `UPDATE orders
			SET subscription_id = $1, subscription_applied_at = now()
			WHERE id = $2
			  AND status = 1
			  AND paid_at IS NOT NULL
			  AND subscription_id IS NULL
			  AND subscription_applied_at IS NULL;`
	tag, err := tx.Exec(ctx, sql, subID, orderID)
	if err != nil {
		return uuid.Nil(), fmt.Errorf("create subscription: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return uuid.Nil(), errors.ErrOrderNotApplicable
	}

	if err = tx.Commit(ctx); err != nil {
		return uuid.Nil(), fmt.Errorf("create subscription: %w", err)
	}

	return subID, nil
}

func (r *subscriptionRepository) CreateTrial(
	ctx context.Context,
	userID uuid.UUID,
	planID uuid.UUID,
	remnawaveID int,
	subscriptionURL string,
	expiresAt time.Time,
) (uuid.UUID, error) {
	sql := `WITH sub AS (
                INSERT INTO subscriptions (user_id, plan_id, remnawave_id, subscription_url, expires_at)
                VALUES ($1, $2, $3, $4, $5)
                RETURNING id
            )
            INSERT INTO trials (user_id, subscription_id)
            SELECT $1, id
            FROM sub
            RETURNING subscription_id;`

	var subID uuid.UUID
	err := r.pool.QueryRow(
		ctx,
		sql,
		userID,
		planID,
		remnawaveID,
		subscriptionURL,
		expiresAt,
	).Scan(&subID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors2.As(err, &pgErr) {
			if pgErr.Code == "23503" && pgErr.ConstraintName == "subscriptions_plan_id_fkey" {
				return uuid.Nil(), errors.ErrPlanNotFound
			}
			if pgErr.Code == "23505" && pgErr.ConstraintName == "trials_pkey" {
				return uuid.Nil(), errors.ErrTrialAlreadyUsed
			}
		}

		return uuid.Nil(), fmt.Errorf("create trial: %w", err)
	}

	return subID, nil
}

func (r *subscriptionRepository) Get(ctx context.Context, subscriptionID uuid.UUID) (Subscription, error) {
	sql := `SELECT id, user_id, plan_id, remnawave_id, subscription_url, expires_at, created_at
			FROM subscriptions
			WHERE id = $1;`

	var sub Subscription
	err := r.pool.QueryRow(ctx, sql, subscriptionID).Scan(
		&sub.ID,
		&sub.UserID,
		&sub.PlanID,
		&sub.RemnawaveID,
		&sub.URL,
		&sub.ExpiresAt,
		&sub.CreatedAt,
	)
	if err != nil {
		switch {
		case errors2.Is(err, pgx.ErrNoRows):
			return Subscription{}, errors.ErrSubscriptionNotFound
		default:
			return Subscription{}, fmt.Errorf("get subscription: %w", err)
		}
	}

	return sub, nil
}

func (r *subscriptionRepository) GetAll(ctx context.Context) ([]Subscription, error) {
	sql := `SELECT id, user_id, plan_id, remnawave_id, subscription_url, expires_at, created_at
			FROM subscriptions
			ORDER BY created_at ASC, id ASC;`

	rows, err := r.pool.Query(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("get all subscriptions: %w", err)
	}
	defer rows.Close()

	var subs []Subscription
	for rows.Next() {
		var sub Subscription
		err = rows.Scan(
			&sub.ID,
			&sub.UserID,
			&sub.PlanID,
			&sub.RemnawaveID,
			&sub.URL,
			&sub.ExpiresAt,
			&sub.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("get all subscriptions: %w", err)
		}

		subs = append(subs, sub)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("get all subscriptions: %w", err)
	}

	return subs, nil
}

func (r *subscriptionRepository) GetForUser(ctx context.Context, userID uuid.UUID) ([]Subscription, error) {
	sql := `SELECT id, user_id, plan_id, remnawave_id, subscription_url, expires_at, created_at
			FROM subscriptions
			WHERE user_id = $1;`

	rows, err := r.pool.Query(ctx, sql, userID)
	if err != nil {
		return nil, fmt.Errorf("get subscriptions for user: %w", err)
	}
	defer rows.Close()

	var subs []Subscription
	for rows.Next() {
		var sub Subscription
		err = rows.Scan(
			&sub.ID,
			&sub.UserID,
			&sub.PlanID,
			&sub.RemnawaveID,
			&sub.URL,
			&sub.ExpiresAt,
			&sub.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("get subscriptions for user: %w", err)
		}

		subs = append(subs, sub)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("get subscriptions for user: %w", err)
	}

	return subs, nil
}

func (r *subscriptionRepository) GetByOrder(ctx context.Context, orderID uuid.UUID) (Subscription, error) {
	sql := `SELECT s.id, s.user_id, s.plan_id, s.remnawave_id,
               s.subscription_url, s.expires_at, s.created_at
        FROM subscriptions s
        JOIN orders o ON o.subscription_id = s.id
        WHERE o.id = $1;`

	var sub Subscription
	err := r.pool.QueryRow(ctx, sql, orderID).Scan(
		&sub.ID,
		&sub.UserID,
		&sub.PlanID,
		&sub.RemnawaveID,
		&sub.URL,
		&sub.ExpiresAt,
		&sub.CreatedAt,
	)
	if err != nil {
		switch {
		case errors2.Is(err, pgx.ErrNoRows):
			return Subscription{}, errors.ErrSubscriptionNotFound
		default:
			return Subscription{}, fmt.Errorf("get subscription: %w", err)
		}
	}

	return sub, nil
}

func (r *subscriptionRepository) Renew(
	ctx context.Context,
	orderID uuid.UUID,
) (time.Time, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return time.Time{}, fmt.Errorf("subscription renewal: %w", err)
	}
	defer tx.Rollback(ctx)

	sql := `UPDATE orders
            SET subscription_applied_at = now()
            WHERE id = $1
                AND status = 1
                AND paid_at IS NOT NULL
                AND subscription_id IS NOT NULL
                AND subscription_applied_at IS NULL
            RETURNING subscription_id, duration_days, paid_at;`

	var subscriptionID uuid.UUID
	var durationDays int
	var paidAt time.Time

	err = tx.QueryRow(ctx, sql, orderID).Scan(
		&subscriptionID,
		&durationDays,
		&paidAt,
	)
	if err != nil {
		if errors2.Is(err, pgx.ErrNoRows) {
			return time.Time{}, errors.ErrOrderNotApplicable
		}

		return time.Time{}, fmt.Errorf("subscription renewal: %w", err)
	}

	sql = `UPDATE subscriptions
           SET expires_at = GREATEST(expires_at, $1)
               + $2 * INTERVAL '24 hours'
           WHERE id = $3
           RETURNING expires_at;`

	var expiresAt time.Time
	err = tx.QueryRow(
		ctx,
		sql,
		paidAt,
		durationDays,
		subscriptionID,
	).Scan(&expiresAt)
	if err != nil {
		if errors2.Is(err, pgx.ErrNoRows) {
			return time.Time{}, errors.ErrSubscriptionNotFound
		}

		return time.Time{}, fmt.Errorf("subscription renewal: %w", err)
	}

	if err = tx.Commit(ctx); err != nil {
		return time.Time{}, fmt.Errorf("subscription renewal: %w", err)
	}

	return expiresAt, nil
}
