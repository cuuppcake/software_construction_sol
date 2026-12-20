package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"

	"vyshmarket/internal/events"
	"vyshmarket/internal/orders"
	"vyshmarket/internal/outbox"
)

type Store struct{ db *sql.DB }

func NewStore(db *sql.DB) *Store { return &Store{db: db} }

func (s *Store) CreateWithOutbox(ctx context.Context, o *orders.Order) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `INSERT INTO orders(id,user_id,amount,description,status)
		VALUES ($1,$2,$3,$4,$5)`, o.ID(), o.UserID(), o.Amount(), o.Description(), o.Status())
	if err != nil {
		return err
	}

	request := events.Request{MessageID: uuid.NewString(), OrderID: o.ID(), UserID: o.UserID(), Amount: o.Amount()}
	if err = outbox.Add(ctx, tx, request.MessageID, o.ID(), request); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) List(ctx context.Context, userID string) ([]*orders.Order, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,amount,description,status FROM orders
		WHERE user_id=$1 ORDER BY created_at DESC,id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*orders.Order
	for rows.Next() {
		var id, description, status string
		var amount int64
		if err = rows.Scan(&id, &amount, &description, &status); err != nil {
			return nil, err
		}
		list = append(list, orders.RestoreOrder(id, userID, amount, description, status))
	}
	return list, rows.Err()
}

func (s *Store) Status(ctx context.Context, userID, id string) (string, error) {
	var status string
	err := s.db.QueryRowContext(ctx, "SELECT status FROM orders WHERE user_id=$1 AND id=$2", userID, id).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return "", orders.ErrMissing
	}
	return status, err
}

func (s *Store) Complete(ctx context.Context, id, status string) error {
	//повторный результат не меняет завершённый заказ
	_, err := s.db.ExecContext(ctx, "UPDATE orders SET status=$1 WHERE id=$2 AND status='NEW'", status, id)
	return err
}
