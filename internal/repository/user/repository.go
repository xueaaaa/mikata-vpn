package user

import (
	"context"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository interface {
	Create(ctx context.Context, telegramId int64, username *string) (uuid.UUID, error)
	Get(ctx context.Context, telegramId int64) (User, error)
}

type userRepository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) UserRepository {
	return &userRepository{
		pool: pool,
	}
}

func (r *userRepository) Create(ctx context.Context, telegramId int64, username *string) (uuid.UUID, error) {
	sql := `INSERT INTO users (TelegramID, Username)
			VALUES ($1, $2)
			RETURNING id;`

	var id uuid.UUID
	err := r.pool.QueryRow(ctx, sql, telegramId, username).Scan(&id)
	if err != nil {
		return uuid.Nil(), err
	}
	return id, nil
}

func (r *userRepository) Get(ctx context.Context, telegramId int64) (User, error) {
	sql := `SELECT ID, TelegramID, Username, AccessLevel, Blocked, CreatedAt
			FROM users
			WHERE TelegramID = $1;`

	var user User
	err := r.pool.QueryRow(ctx, sql, telegramId).Scan(
		&user.ID,
		&user.TelegramID,
		&user.Username,
		&user.AccessLevel,
		&user.Blocked,
		&user.CreatedAt,
	)
	if err != nil {
		return User{}, err
	}
	return user, nil
}
