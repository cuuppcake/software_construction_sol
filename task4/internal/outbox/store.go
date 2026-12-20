package outbox

import (
	"context"
	"database/sql"
	"encoding/json"
)

func Add(ctx context.Context, tx *sql.Tx, id, orderID string, event any) error {
	body, err := json.Marshal(event)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO outbox(message_id,order_id,payload)
		VALUES ($1,$2,$3)`, id, orderID, string(body))
	return err
}

type Store struct{ db *sql.DB }

func NewStore(db *sql.DB) *Store { return &Store{db: db} }

func (s *Store) Next(ctx context.Context) (string, []byte, error) {
	var id string
	var body []byte
	err := s.db.QueryRowContext(ctx, `SELECT message_id,payload FROM outbox
		WHERE sent_at IS NULL ORDER BY created_at LIMIT 1`).Scan(&id, &body)
	if err == sql.ErrNoRows {
		return "", nil, nil
	}
	return id, body, err
}

func (s *Store) MarkSent(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE outbox SET sent_at=now() WHERE message_id=$1", id)
	return err
}
