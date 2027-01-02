package user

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

type UserRepository interface {
	Create(ctx context.Context, telegramID int64, username *string) (uuid.UUID, error)
	CreateAdmin(ctx context.Context, telegramID int64, username *string) (uuid.UUID, error)
	Get(ctx context.Context, telegramID int64) (User, error)
	UsedTrial(ctx context.Context, userID uuid.UUID) (bool, error)
	ChangeUsername(ctx context.Context, telegramID int64, newUsername string) error
	Block(ctx context.Context, telegramID int64, blocked bool) error
	Delete(ctx context.Context, telegramID int64) error
}

type userRepository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) UserRepository {
	return &userRepository{
		pool: pool,
	}
}

func (r *userRepository) Create(ctx context.Context, telegramID int64, username *string) (uuid.UUID, error) {
	sql := `INSERT INTO users (telegram_id, username)
			VALUES ($1, $2)
			RETURNING id;`

	var id uuid.UUID
	err := r.pool.QueryRow(ctx, sql, telegramID, username).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors2.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "users_telegram_id_key" {
			return uuid.Nil(), errors.ErrUserAlreadyExists
		}

		return uuid.Nil(), fmt.Errorf("create user: %w", err)
	}
	return id, nil
}

func (r *userRepository) CreateAdmin(ctx context.Context, telegramID int64, username *string) (uuid.UUID, error) {
	sql := `INSERT INTO users (telegram_id, username, access_level)
			VALUES ($1, $2, 1)
			ON CONFLICT (telegram_id) DO UPDATE 
			SET access_level = EXCLUDED.access_level
			RETURNING id;`

	var id uuid.UUID
	err := r.pool.QueryRow(ctx, sql, telegramID, username).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors2.As(err, &pgErr) &&
			pgErr.Code == "23505" &&
			pgErr.ConstraintName == "users_telegram_id_key" {
			return uuid.Nil(), errors.ErrUserAlreadyExists
		}

		return uuid.Nil(), fmt.Errorf("create admin: %w", err)
	}
	return id, nil
}

func (r *userRepository) Get(ctx context.Context, telegramID int64) (User, error) {
	sql := `SELECT id, telegram_id, username, access_level, blocked, created_at
			FROM users
			WHERE telegram_id = $1;`

	var user User
	err := r.pool.QueryRow(ctx, sql, telegramID).Scan(
		&user.ID,
		&user.TelegramID,
		&user.Username,
		&user.AccessLevel,
		&user.Blocked,
		&user.CreatedAt,
	)
	if err != nil {
		if errors2.Is(err, pgx.ErrNoRows) {
			return User{}, errors.ErrUserNotFound
		}

		return User{}, fmt.Errorf("get user by telegram ID: %w", err)
	}
	return user, nil
}

func (r *userRepository) UsedTrial(ctx context.Context, userID uuid.UUID) (bool, error) {
	sql := `SELECT EXISTS(
        SELECT 1 FROM trials WHERE user_id = $1
    );`

	var used bool
	err := r.pool.QueryRow(ctx, sql, userID).Scan(&used)
	if err != nil {
		return false, fmt.Errorf("check if user used trial: %w", err)
	}

	return used, nil
}

func (r *userRepository) ChangeUsername(ctx context.Context, telegramID int64, newUsername string) error {
	sql := `UPDATE users
			SET username = $1
			WHERE telegram_id = $2;`

	tag, err := r.pool.Exec(ctx, sql, newUsername, telegramID)
	if err != nil {
		return fmt.Errorf("change username: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrUserNotFound
	}

	return nil
}

func (r *userRepository) Block(ctx context.Context, telegramID int64, blocked bool) error {
	sql := `UPDATE users
			SET blocked = $1
			WHERE telegram_id = $2;`

	tag, err := r.pool.Exec(ctx, sql, blocked, telegramID)
	if err != nil {
		return fmt.Errorf("block user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrUserNotFound
	}

	return nil
}

func (r *userRepository) Delete(ctx context.Context, telegramID int64) error {
	sql := `DELETE FROM users
			WHERE telegram_id = $1;`

	tag, err := r.pool.Exec(ctx, sql, telegramID)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrUserNotFound
	}

	return nil
}
