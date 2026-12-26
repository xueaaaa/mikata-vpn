package notification

import (
	"context"
	errors2 "errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xueaaaa/mikata-vpn/internal/errors"
)

type NotificationRepository interface {
	Create(
		ctx context.Context,
		userIDs []uuid.UUID,
		_type int,
		message string,
		sendAt time.Time,
	) (uuid.UUID, error)
	GetUnsent(ctx context.Context) ([]Notification, error)
	Get(ctx context.Context, ID uuid.UUID) (Notification, error)
	MarkSent(ctx context.Context, notificationID uuid.UUID, userID uuid.UUID) error
}

type notificationRepository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) NotificationRepository {
	return &notificationRepository{
		pool: pool,
	}
}

func (r *notificationRepository) Create(ctx context.Context, userIDs []uuid.UUID, _type int, message string, sendAt time.Time) (uuid.UUID, error) {
	sql := `INSERT INTO notifications (type, message, send_at)
			VALUES ($1, $2, $3)
			RETURNING id;`

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return uuid.Nil(), fmt.Errorf("create notification: %w", err)
	}
	defer tx.Rollback(ctx)

	var id uuid.UUID
	err = tx.QueryRow(ctx, sql, _type, message, sendAt).Scan(&id)
	if err != nil {
		return uuid.Nil(), fmt.Errorf("create notification: %w", err)
	}

	if userIDs != nil && len(userIDs) == 0 {
		sql = `INSERT INTO notification_recipients (notification_id, user_id)
				SELECT $1, id
				FROM users
				WHERE blocked = false;`

		_, err = tx.Exec(ctx, sql, id)
		if err != nil {
			return uuid.Nil(), fmt.Errorf("create notification: %w", err)
		}
	} else {
		for _, uID := range userIDs {
			err = r.createNotificationRecipient(ctx, tx, id, uID)
			if err != nil {
				return uuid.Nil(), fmt.Errorf("create notification: %w", err)
			}
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return uuid.Nil(), fmt.Errorf("create notification: %w", err)
	}

	return id, nil
}

func (r *notificationRepository) GetUnsent(ctx context.Context) ([]Notification, error) {
	sql := `SELECT n.id
			FROM notifications n
			WHERE n.send_at <= now()
			  AND EXISTS (
				SELECT 1
				FROM notification_recipients nr
				JOIN users u ON u.id = nr.user_id
				WHERE nr.notification_id = n.id
				  AND nr.sent_at IS NULL
				  AND u.blocked = false
			  )
			ORDER BY n.created_at ASC;`

	rows, err := r.pool.Query(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("get unsent notifications: %w", err)
	}
	defer rows.Close()

	ids := make([]uuid.UUID, 0)
	for rows.Next() {
		var id uuid.UUID
		err = rows.Scan(&id)
		if err != nil {
			return nil, fmt.Errorf("get unsent notifications: %w", err)
		}

		ids = append(ids, id)
	}
	if rows.Err() != nil {
		return nil, fmt.Errorf("get unsent notifications: %w", rows.Err())
	}

	notifications := make([]Notification, len(ids))
	for i, id := range ids {
		notification, err := r.Get(ctx, id)
		if err != nil {
			return nil, err
		}

		notifications[i] = notification
	}

	return notifications, nil
}

func (r *notificationRepository) Get(ctx context.Context, ID uuid.UUID) (Notification, error) {
	sql := `SELECT id, type, message, created_at, send_at
			FROM notifications
			WHERE id = $1;`

	var notification Notification
	err := r.pool.QueryRow(ctx, sql, ID).Scan(
		&notification.ID,
		&notification.Type,
		&notification.Message,
		&notification.CreatedAt,
		&notification.SendAt,
	)
	if err != nil {
		if errors2.Is(err, pgx.ErrNoRows) {
			return Notification{}, errors.ErrNotificationNotFound
		}

		return Notification{}, fmt.Errorf("get notification: %w", err)
	}

	sql = `SELECT nr.notification_id, nr.user_id, u.telegram_id, nr.sent_at
			FROM notification_recipients nr
			JOIN users u ON u.id = nr.user_id
			WHERE nr.notification_id = $1
			  AND u.blocked = false;`

	rows, err := r.pool.Query(ctx, sql, notification.ID)
	if err != nil {
		return Notification{}, fmt.Errorf("get notification: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var recipient NotificationRecipient
		err = rows.Scan(
			&recipient.NotificationID,
			&recipient.UserID,
			&recipient.TelegramID,
			&recipient.SentAt,
		)
		if err != nil {
			return Notification{}, fmt.Errorf("get notification: %w", err)
		}

		notification.Recipients = append(notification.Recipients, recipient)
	}
	if rows.Err() != nil {
		return Notification{}, fmt.Errorf("get notification: %w", rows.Err())
	}

	return notification, nil
}

func (r *notificationRepository) MarkSent(ctx context.Context, notificationID uuid.UUID, userID uuid.UUID) error {
	sql := `UPDATE notification_recipients
			SET sent_at = COALESCE(sent_at, now())
			WHERE notification_id = $1 AND user_id = $2;`

	tag, err := r.pool.Exec(ctx, sql, notificationID, userID)
	if err != nil {
		return fmt.Errorf("mark notification as sent: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.ErrNotificationNotFound
	}

	return nil
}

func (r *notificationRepository) createNotificationRecipient(
	ctx context.Context,
	tx pgx.Tx,
	notificationID uuid.UUID,
	userID uuid.UUID) error {
	sql := `INSERT INTO notification_recipients (notification_id, user_id)
			VALUES ($1, $2);`

	_, err := tx.Exec(ctx, sql, notificationID, userID)
	if err != nil {
		return err
	}

	return nil
}
