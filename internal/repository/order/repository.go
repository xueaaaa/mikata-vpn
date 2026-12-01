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
		paymentMethodID uuid.UUID,
	) (uuid.UUID, error)
	Get(ctx context.Context, ID uuid.UUID) (Order, error)
	GetForUser(ctx context.Context, userID uuid.UUID) ([]Order, error)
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
	paymentMethodID uuid.UUID,
) (uuid.UUID, error) {
	sql := `INSERT INTO orders (user_id, plan_id, payment_method_id, price, currency, devices_supported, traffic_limit_gb, duration_days)
			SELECT $1, p.id, pm.id, ppm.price, ppm.currency, p.devices_supported, p.traffic_limit_gb, p.duration_days
			FROM plan_payment_methods ppm
			JOIN plans p ON p.id = ppm.plan_id
			JOIN payment_methods pm ON pm.id = ppm.payment_method_id
			JOIN payment_providers pp ON pp.id = pm.provider_id
			WHERE ppm.plan_id = $2 AND ppm.payment_method_id = $3 AND ppm.is_active AND p.is_active AND pm.is_active AND pp.is_active
			RETURNING id;`

	var id uuid.UUID
	err := r.pool.QueryRow(ctx, sql, userID, planID, paymentMethodID).Scan(&id)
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

const selectOrder = `SELECT id, user_id, plan_id, price, currency, devices_supported, traffic_limit_gb,
			duration_days, status, created_at, updated_at, paid_at
			FROM orders`

func (r *orderRepository) Get(ctx context.Context, ID uuid.UUID) (Order, error) {
	sql := selectOrder + ` WHERE id = $1;`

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
	sql := selectOrder + ` WHERE user_id = $1
			ORDER BY created_at DESC, id DESC;`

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

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get orders for user: %w", err)
	}

	return orders, nil
}

func scanOrder(row pgx.Row) (Order, error) {
	var order Order
	err := row.Scan(
		&order.ID,
		&order.UserID,
		&order.PlanID,
		&order.Price,
		&order.Currency,
		&order.DevicesSupported,
		&order.TrafficLimitGB,
		&order.DurationDays,
		&order.Status,
		&order.CreatedAt,
		&order.UpdatedAt,
		&order.PaidAt,
	)
	return order, err
}
