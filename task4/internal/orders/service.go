package orders

import (
	"context"

	"github.com/google/uuid"
)

type Service struct{ store Repository }

func NewService(store Repository) *Service { return &Service{store: store} }

func (s *Service) Create(ctx context.Context, userID string, amount int64, description string) (*Order, error) {
	order, err := NewOrder(userID, amount, description)
	if err != nil {
		return nil, err
	}
	if err = s.store.CreateWithOutbox(ctx, order); err != nil {
		return nil, err
	}
	return order, nil
}

func (s *Service) List(ctx context.Context, userID string) ([]*Order, error) {
	return s.store.List(ctx, userID)
}

func (s *Service) Status(ctx context.Context, userID, id string) (string, error) {
	if uuid.Validate(id) != nil {
		return "", ErrMissing
	}
	return s.store.Status(ctx, userID, id)
}
