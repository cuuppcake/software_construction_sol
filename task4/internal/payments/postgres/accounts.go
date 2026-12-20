package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/lib/pq"

	"vyshmarket/internal/payments"
)

type Store struct{ db *sql.DB }

func NewStore(db *sql.DB) *Store { return &Store{db: db} }

func (s *Store) Create(ctx context.Context, userID string) error {
	result, err := s.db.ExecContext(ctx, "INSERT INTO accounts(user_id) VALUES ($1) ON CONFLICT DO NOTHING", userID)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err == nil && count == 0 {
		return payments.ErrExists
	}
	return err
}

func (s *Store) TopUp(ctx context.Context, userID string, amount int64) (*payments.Account, error) {
	row := s.db.QueryRowContext(ctx, `UPDATE accounts SET balance=balance+$2
		WHERE user_id=$1 RETURNING balance`, userID, amount)
	return readAccount(row, userID)
}

func (s *Store) Get(ctx context.Context, userID string) (*payments.Account, error) {
	row := s.db.QueryRowContext(ctx, "SELECT balance FROM accounts WHERE user_id=$1", userID)
	return readAccount(row, userID)
}

func readAccount(row *sql.Row, userID string) (*payments.Account, error) {
	var balance int64
	err := row.Scan(&balance)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, payments.ErrMissing
	}
	var dbErr *pq.Error
	if errors.As(err, &dbErr) && dbErr.Code == "22003" {
		return nil, payments.ErrOverflow
	}
	if err != nil {
		return nil, err
	}
	return payments.NewAccount(userID, balance), nil
}
