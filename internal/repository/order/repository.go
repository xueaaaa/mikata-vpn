package order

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

type OrderRepository interface {
	Create(
		ctx context.Context,
		userID uuid.UUID,
		planID uuid.UUID,
		paymentProviderID uuid.UUID,
		subscriptionID *uuid.UUID,
	) (uuid.UUID, error)
	Get(ctx context.Context, ID uuid.UUID) (Order, error)
	GetForUser(ctx context.Context, userID uuid.UUID) ([]Order, error)
	GetUnsynced(ctx context.Context) ([]Order, error)
	MarkSynced(ctx context.Context, id uuid.UUID) (bool, error)
}

type orderRepository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) OrderRepository {
	return &orderRepository{
		pool: pool,
	}
}

func (r *orderRepository) Create(
	ctx context.Context,
	userID uuid.UUID,
	planID uuid.UUID,
	paymentProviderID uuid.UUID,
	subscriptionID *uuid.UUID,
) (uuid.UUID, error) {
	sql := `INSERT INTO orders (
            user_id, plan_id, payment_provider_id,
            price, currency, devices_supported,
            traffic_limit_gb, duration_days, subscription_id
        )
        SELECT $1, p.id, pp.id, ppp.price, ppp.currency,
               p.devices_supported, p.traffic_limit_gb,
               p.duration_days, $4
        FROM plan_payment_providers ppp
        JOIN plans p ON p.id = ppp.plan_id
        JOIN payment_providers pp ON pp.id = ppp.payment_provider_id
        WHERE ppp.plan_id = $2
          AND ppp.payment_provider_id = $3
          AND ppp.is_active
          AND p.is_active
          AND NOT p.is_trial
          AND pp.is_active
          AND ($4::uuid IS NULL OR EXISTS (
              SELECT 1 FROM subscriptions
              WHERE id = $4
                AND user_id = $1
                AND plan_id = $2
          ))
        ON CONFLICT (user_id, plan_id, payment_provider_id, subscription_id)
            WHERE status = 0
        DO UPDATE SET user_id = EXCLUDED.user_id
        RETURNING id;`

	var id uuid.UUID
	err := r.pool.QueryRow(ctx, sql, userID, planID, paymentProviderID, subscriptionID).Scan(&id)
	if err != nil {
		if errors2.Is(err, pgx.ErrNoRows) {
			return uuid.Nil(), errors.ErrOrderOptionUnavailable
		}

		var pgErr *pgconn.PgError
		if errors2.As(err, &pgErr) {
			switch {
			case pgErr.Code == "23503" && pgErr.ConstraintName == "orders_user_id_fkey":
				return uuid.Nil(), errors.ErrUserNotFound
			case pgErr.Code == "23503" && pgErr.ConstraintName == "orders_plan_id_fkey":
				return uuid.Nil(), errors.ErrLinkingPlan
			case pgErr.Code == "23503" && pgErr.ConstraintName == "orders_subscription_fkey":
				return uuid.Nil(), errors.ErrSubscriptionNotFound
			case pgErr.Code == "23514" && pgErr.ConstraintName == "orders_price_check":
				return uuid.Nil(), errors.ErrNegativeOrderPrice
			case pgErr.Code == "23514" && pgErr.ConstraintName == "orders_devices_check":
				return uuid.Nil(), errors.ErrInvalidDevicesCount
			case pgErr.Code == "23514" && pgErr.ConstraintName == "orders_traffic_check":
				return uuid.Nil(), errors.ErrInvalidTrafficLimit
			case pgErr.Code == "23514" && pgErr.ConstraintName == "orders_duration_check":
				return uuid.Nil(), errors.ErrInvalidDurationDays
			}
		}

		return uuid.Nil(), fmt.Errorf("create order: %w", err)
	}

	return id, nil
}

const selectOrder = `SELECT o.id, o.user_id, u.telegram_id, o.plan_id, o.payment_provider_id, o.subscription_id, o.price, o.currency,
			o.devices_supported, o.traffic_limit_gb, o.duration_days, o.status, o.created_at, o.updated_at, o.paid_at, o.subscription_applied_at, o.remnawave_synced_at
			FROM orders o
			JOIN users u ON u.id = o.user_id`

func (r *orderRepository) Get(ctx context.Context, ID uuid.UUID) (Order, error) {
	sql := selectOrder + ` WHERE o.id = $1;`

	order, err := scanOrder(r.pool.QueryRow(ctx, sql, ID))
	if err != nil {
		if errors2.Is(err, pgx.ErrNoRows) {
			return Order{}, errors.ErrOrderNotFound
		}
		return Order{}, fmt.Errorf("get order by ID: %w", err)
	}

	return order, nil
}

func (r *orderRepository) GetForUser(ctx context.Context, userID uuid.UUID) ([]Order, error) {
	sql := selectOrder + ` WHERE o.user_id = $1
			ORDER BY o.created_at DESC, o.id DESC;`

	rows, err := r.pool.Query(ctx, sql, userID)
	if err != nil {
		return nil, fmt.Errorf("get orders for user: %w", err)
	}
	defer rows.Close()

	orders := make([]Order, 0)
	for rows.Next() {
		order, err := scanOrder(rows)
		if err != nil {
			return nil, fmt.Errorf("get orders for user: %w", err)
		}

		orders = append(orders, order)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("get orders for user: %w", err)
	}

	return orders, nil
}

func (r *orderRepository) GetUnsynced(ctx context.Context) ([]Order, error) {
	sql := selectOrder + `
    WHERE o.status = 1
      AND o.paid_at IS NOT NULL
      AND o.remnawave_synced_at IS NULL
    ORDER BY o.paid_at ASC, o.id ASC;`

	rows, err := r.pool.Query(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("get unsynced orders: %w", err)
	}
	defer rows.Close()

	orders := make([]Order, 0)
	for rows.Next() {
		order, err := scanOrder(rows)
		if err != nil {
			return nil, fmt.Errorf("get unsynced orders: %w", err)
		}

		orders = append(orders, order)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("get unsynced orders: %w", err)
	}

	return orders, nil
}

func (r *orderRepository) MarkSynced(ctx context.Context, id uuid.UUID) (bool, error) {
	tag, err := r.pool.Exec(ctx, `UPDATE orders SET remnawave_synced_at = now()
        WHERE id = $1 AND subscription_applied_at IS NOT NULL AND remnawave_synced_at IS NULL`, id)
	if err != nil {
		return false, fmt.Errorf("mark order synced: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

func scanOrder(row pgx.Row) (Order, error) {
	var order Order
	err := row.Scan(
		&order.ID,
		&order.UserID,
		&order.TelegramID,
		&order.PlanID,
		&order.PaymentProviderID,
		&order.SubscriptionID,
		&order.Price,
		&order.Currency,
		&order.DevicesSupported,
		&order.TrafficLimitGB,
		&order.DurationDays,
		&order.Status,
		&order.CreatedAt,
		&order.UpdatedAt,
		&order.PaidAt,
		&order.SubscriptionAppliedAt,
		&order.RemnawaveSyncedAt,
	)
	return order, err
}
