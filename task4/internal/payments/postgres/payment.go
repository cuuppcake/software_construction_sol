package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"

	"vyshmarket/internal/events"
	"vyshmarket/internal/outbox"
)

func (s *Store) ProcessNext(ctx context.Context) (bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	var request events.Request
	err = tx.QueryRowContext(ctx, `SELECT order_id,user_id,amount FROM inbox
		WHERE processed_at IS NULL ORDER BY received_at LIMIT 1 FOR UPDATE SKIP LOCKED`).
		Scan(&request.OrderID, &request.UserID, &request.Amount)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	success, err := charge(ctx, tx, request)
	if err != nil {
		return false, err
	}
	result := events.Result{MessageID: uuid.NewString(), OrderID: request.OrderID, Success: &success}
	if err = outbox.Add(ctx, tx, result.MessageID, result.OrderID, result); err != nil {
		return false, err
	}
	_, err = tx.ExecContext(ctx, "UPDATE inbox SET processed_at=now() WHERE order_id=$1", request.OrderID)
	if err != nil {
		return false, err
	}
	return true, tx.Commit()
}

func charge(ctx context.Context, tx *sql.Tx, r events.Request) (bool, error) {
	//проверяем остаток и списываем деньги одним запросом
	result, err := tx.ExecContext(ctx, `UPDATE accounts SET balance=balance-$2
		WHERE user_id=$1 AND balance >= $2`, r.UserID, r.Amount)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count == 1, err
}
