package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/portfolio/portfolio-api/internal/domain"
)

// MessageRepository provides data access for the messages table, backing the
// public contact submission flow (Req 12).
type MessageRepository struct {
	*Base
}

// NewMessageRepository constructs a MessageRepository backed by the pool.
func NewMessageRepository(pool *pgxpool.Pool) *MessageRepository {
	return &MessageRepository{Base: NewBase(pool)}
}

// List returns all messages ordered by created_at descending (Req 13.1).
func (r *MessageRepository) List(ctx context.Context) ([]domain.Message, error) {
	const query = `SELECT id, sender_name, sender_email, body, is_read, notify_failed, created_at
		FROM messages ORDER BY created_at DESC`
	return QueryAll[domain.Message](ctx, r.Pool(), query)
}

// Create inserts a new contact message and populates its generated ID and
// created_at timestamp (Req 12.1).
func (r *MessageRepository) Create(ctx context.Context, m *domain.Message) error {
	const query = `INSERT INTO messages (id, sender_name, sender_email, body)
		VALUES (gen_random_uuid(), $1, $2, $3)
		RETURNING id, created_at`
	row := r.Pool().QueryRow(ctx, query, m.SenderName, m.SenderEmail, m.Body)
	return translateError(row.Scan(&m.ID, &m.CreatedAt))
}

// SetNotifyFailed marks a persisted message as having failed admin
// notification. The message itself is retained so the failure is recorded
// without losing the submission (Req 12.5).
func (r *MessageRepository) SetNotifyFailed(ctx context.Context, id string) error {
	const query = `UPDATE messages SET notify_failed = true WHERE id = $1`
	tag, err := r.Pool().Exec(ctx, query, id)
	if err != nil {
		return translateError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// MarkRead sets is_read = true for the message with the given ID. Returns
// ErrNotFound when no row matches the ID (Req 13.3).
func (r *MessageRepository) MarkRead(ctx context.Context, id string) error {
	const query = `UPDATE messages SET is_read = true WHERE id = $1`
	tag, err := r.Pool().Exec(ctx, query, id)
	if err != nil {
		return translateError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// Delete removes a message by ID. Returns ErrNotFound when no row matches the
// ID (Req 13.4).
func (r *MessageRepository) Delete(ctx context.Context, id string) error {
	const query = `DELETE FROM messages WHERE id = $1`
	tag, err := r.Pool().Exec(ctx, query, id)
	if err != nil {
		return translateError(err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
