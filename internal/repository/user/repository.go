package user

import (
	"context"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository interface {
	Create(ctx context.Context, telegramId int64, username *string) (uuid.UUID, error)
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
