package postgres

import (
	"context"

	"vyshmarket/internal/events"
)

func (s *Store) Save(ctx context.Context, r events.Request) error {
	//один заказ может прийти с разными идентификаторами сообщений
	_, err := s.db.ExecContext(ctx, `INSERT INTO inbox(message_id,order_id,user_id,amount)
		VALUES ($1,$2,$3,$4) ON CONFLICT DO NOTHING`, r.MessageID, r.OrderID, r.UserID, r.Amount)
	return err
}
