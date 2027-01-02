package plan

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

type PlanRepository interface {
	Create(
		ctx context.Context,
		name string,
		description *string,
		devicesSupported int,
		trafficLimitGB *int,
		durationDays int,
		isActive bool,
	) (uuid.UUID, error)
	CreateTrial(
		ctx context.Context,
		name string,
		description *string,
		devicesSupported int,
		trafficLimitGB *int,
		durationDays int,
		isActive bool,
	) (uuid.UUID, error)
	Get(ctx context.Context, ID uuid.UUID) (Plan, error)
	GetAll(ctx context.Context) ([]Plan, error)
	GetTrial(ctx context.Context) (Plan, error)
	GetAllTrials(ctx context.Context) ([]Plan, error)
	ChangeName(ctx context.Context, ID uuid.UUID, newName string) error
	ChangeDescription(ctx context.Context, ID uuid.UUID, newDesc *string) error
	ChangeDevicesSupported(ctx context.Context, ID uuid.UUID, newCount int) error
	ChangeTrafficLimit(ctx context.Context, ID uuid.UUID, newTrafficLimGB *int) error
	ChangeDuration(ctx context.Context, ID uuid.UUID, newDurationDays int) error
	ChangeActive(ctx context.Context, ID uuid.UUID, isActive bool) error
	Delete(ctx context.Context, ID uuid.UUID) error
}

type planRepository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) PlanRepository {
	return &planRepository{
		pool: pool,
	}
}

func (r *planRepository) Create(
	ctx context.Context,
	name string,
	description *string,
	devicesSupported int,
	trafficLimitGB *int,
	durationDays int,
	isActive bool,
) (uuid.UUID, error) {
	sql := `INSERT INTO plans (name, description, devices_supported, traffic_limit_gb, duration_days, is_active)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id;`

	var id uuid.UUID
	err := r.pool.QueryRow(ctx, sql,
		name,
		description,
		devicesSupported,
		trafficLimitGB,
		durationDays,
		isActive,
	).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors2.As(err, &pgErr) {
			switch {
			case pgErr.Code == "23514" &&
				pgErr.ConstraintName == "plans_devices_check":
				return uuid.Nil(), errors.ErrInvalidDevicesCount
			case pgErr.Code == "23514" &&
				pgErr.ConstraintName == "plans_traffic_check":
				return uuid.Nil(), errors.ErrInvalidTrafficLimit
			case pgErr.Code == "23514" &&
				pgErr.ConstraintName == "plans_duration_check":
				return uuid.Nil(), errors.ErrInvalidDurationDays
			}
		}

		return uuid.Nil(), fmt.Errorf("create plan: %w", err)
	}

	return id, nil
}

func (r *planRepository) CreateTrial(
	ctx context.Context,
	name string,
	description *string,
	devicesSupported int,
	trafficLimitGB *int,
	durationDays int,
	isActive bool,
) (uuid.UUID, error) {
	sql := `INSERT INTO plans (name, description, devices_supported, traffic_limit_gb, duration_days, is_active, is_trial)
			VALUES ($1, $2, $3, $4, $5, $6, true)
			RETURNING id;`

	var id uuid.UUID
	err := r.pool.QueryRow(ctx, sql,
		name,
		description,
		devicesSupported,
		trafficLimitGB,
		durationDays,
		isActive,
	).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors2.As(err, &pgErr) {
			switch {
			case pgErr.Code == "23505" &&
				pgErr.ConstraintName == "plans_one_active_trial":
				return uuid.Nil(), errors.ErrTrialAlreadyExists
			case pgErr.Code == "23514" &&
				pgErr.ConstraintName == "plans_devices_check":
				return uuid.Nil(), errors.ErrInvalidDevicesCount
			case pgErr.Code == "23514" &&
				pgErr.ConstraintName == "plans_traffic_check":
				return uuid.Nil(), errors.ErrInvalidTrafficLimit
			case pgErr.Code == "23514" &&
				pgErr.ConstraintName == "plans_duration_check":
				return uuid.Nil(), errors.ErrInvalidDurationDays
			}
		}

		return uuid.Nil(), fmt.Errorf("create trial plan: %w", err)
	}

	return id, nil
}

const selectQuery = `SELECT id, name, description, devices_supported, traffic_limit_gb, duration_days, is_active, is_trial, created_at, updated_at
			FROM plans`

func (r *planRepository) Get(ctx context.Context, ID uuid.UUID) (Plan, error) {
	sql := selectQuery + ` WHERE id = $1;`

	var plan Plan
	err := r.pool.QueryRow(ctx, sql, ID).Scan(
		&plan.ID,
		&plan.Name,
		&plan.Description,
		&plan.DevicesSupported,
		&plan.TrafficLimitGB,
		&plan.DurationDays,
		&plan.IsActive,
		&plan.IsTrial,
		&plan.CreatedAt,
		&plan.UpdatedAt,
	)
	if err != nil {
		if errors2.Is(err, pgx.ErrNoRows) {
			return Plan{}, errors.ErrPlanNotFound
		}
		return Plan{}, fmt.Errorf("get plan by ID: %w", err)
	}

	return plan, nil
}

func (r *planRepository) GetAll(ctx context.Context) ([]Plan, error) {
	sql := selectQuery + ` 
			WHERE is_trial IS false
			ORDER BY name ASC, 
					duration_days ASC,
					devices_supported ASC, 
					traffic_limit_gb ASC, 
					id ASC;`

	rows, err := r.pool.Query(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("get all plans: %w", err)
	}
	defer rows.Close()

	plans := make([]Plan, 0)
	for rows.Next() {
		var plan Plan
		err = rows.Scan(
			&plan.ID,
			&plan.Name,
			&plan.Description,
			&plan.DevicesSupported,
			&plan.TrafficLimitGB,
			&plan.DurationDays,
			&plan.IsActive,
			&plan.IsTrial,
			&plan.CreatedAt,
			&plan.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("get all plans: %w", err)
		}

		plans = append(plans, plan)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get all plans: %w", err)
	}

	return plans, nil
}

func (r *planRepository) GetTrial(ctx context.Context) (Plan, error) {
	sql := selectQuery + ` WHERE is_trial = TRUE AND is_active = TRUE
			LIMIT 1;`

	var trial Plan
	err := r.pool.QueryRow(ctx, sql).Scan(
		&trial.ID,
		&trial.Name,
		&trial.Description,
		&trial.DevicesSupported,
		&trial.TrafficLimitGB,
		&trial.DurationDays,
		&trial.IsActive,
		&trial.IsTrial,
		&trial.CreatedAt,
		&trial.UpdatedAt,
	)
	if err != nil {
		if errors2.Is(err, pgx.ErrNoRows) {
			return Plan{}, errors.ErrPlanNotFound
		}

		return Plan{}, fmt.Errorf("get trial plan: %w", err)
	}

	return trial, nil
}

func (r *planRepository) GetAllTrials(ctx context.Context) ([]Plan, error) {
	sql := selectQuery + ` WHERE is_trial = TRUE
			ORDER BY is_active DESC, created_at DESC, id DESC;`

	rows, err := r.pool.Query(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("get trial plans: %w", err)
	}
	defer rows.Close()

	plans := make([]Plan, 0)
	for rows.Next() {
		var plan Plan
		err = rows.Scan(
			&plan.ID,
			&plan.Name,
			&plan.Description,
			&plan.DevicesSupported,
			&plan.TrafficLimitGB,
			&plan.DurationDays,
			&plan.IsActive,
			&plan.IsTrial,
			&plan.CreatedAt,
			&plan.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("get trial plans: %w", err)
		}

		plans = append(plans, plan)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get trial plans: %w", err)
	}

	return plans, nil
}

func (r *planRepository) ChangeName(ctx context.Context, ID uuid.UUID, newName string) error {
	sql := `UPDATE plans
			SET name = $1, updated_at = now()
			WHERE id = $2;`

	tag, err := r.pool.Exec(ctx, sql, newName, ID)
	if err != nil {
		return fmt.Errorf("change plan name: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrPlanNotFound
	}

	return nil
}

func (r *planRepository) ChangeDescription(ctx context.Context, ID uuid.UUID, newDesc *string) error {
	sql := `UPDATE plans
			SET description = $1, updated_at = now()
			WHERE id = $2;`

	tag, err := r.pool.Exec(ctx, sql, newDesc, ID)
	if err != nil {
		return fmt.Errorf("change plan description: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrPlanNotFound
	}

	return nil
}

func (r *planRepository) ChangeDevicesSupported(ctx context.Context, ID uuid.UUID, newCount int) error {
	sql := `UPDATE plans
			SET devices_supported = $1, updated_at = now()
			WHERE id = $2;`

	tag, err := r.pool.Exec(ctx, sql, newCount, ID)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors2.As(err, &pgErr) && pgErr.Code == "23514" &&
			pgErr.ConstraintName == "plans_devices_check" {
			return errors.ErrInvalidDevicesCount
		}

		return fmt.Errorf("change plan devices count: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrPlanNotFound
	}

	return nil
}

func (r *planRepository) ChangeTrafficLimit(ctx context.Context, ID uuid.UUID, newTrafficLimGB *int) error {
	sql := `UPDATE plans
			SET traffic_limit_gb = $1, updated_at = now()
			WHERE id = $2;`

	tag, err := r.pool.Exec(ctx, sql, newTrafficLimGB, ID)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors2.As(err, &pgErr) && pgErr.Code == "23514" &&
			pgErr.ConstraintName == "plans_traffic_check" {
			return errors.ErrInvalidTrafficLimit
		}

		return fmt.Errorf("change plan traffic limit: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrPlanNotFound
	}

	return nil
}

func (r *planRepository) ChangeDuration(ctx context.Context, ID uuid.UUID, newDurationDays int) error {
	sql := `UPDATE plans
			SET duration_days = $1, updated_at = now()
			WHERE id = $2;`

	tag, err := r.pool.Exec(ctx, sql, newDurationDays, ID)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors2.As(err, &pgErr) && pgErr.Code == "23514" &&
			pgErr.ConstraintName == "plans_duration_check" {
			return errors.ErrInvalidDurationDays
		}

		return fmt.Errorf("change plan duration: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrPlanNotFound
	}

	return nil
}

func (r *planRepository) ChangeActive(ctx context.Context, ID uuid.UUID, isActive bool) error {
	sql := `UPDATE plans
			SET is_active = $1, updated_at = now()
			WHERE id = $2;`

	tag, err := r.pool.Exec(ctx, sql, isActive, ID)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors2.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "plans_one_active_trial" {
			return errors.ErrTrialAlreadyExists
		}

		return fmt.Errorf("change plan active status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrPlanNotFound
	}

	return nil
}

func (r *planRepository) Delete(ctx context.Context, ID uuid.UUID) error {
	sql := `DELETE FROM plans
			WHERE id = $1;`

	tag, err := r.pool.Exec(ctx, sql, ID)
	if err != nil {
		return fmt.Errorf("delete plan: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrPlanNotFound
	}

	return nil
}
