package payments

import (
	"context"
	"strings"
)

type Service struct{ store Accounts }

func NewService(store Accounts) *Service { return &Service{store: store} }

func (s *Service) Create(ctx context.Context, userID string) (*Account, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, ErrUser
	}
	if err := s.store.Create(ctx, userID); err != nil {
		return nil, err
	}
	return NewAccount(userID, 0), nil
}

func (s *Service) TopUp(ctx context.Context, userID string, amount int64) (*Account, error) {
	if amount <= 0 {
		return nil, ErrAmount
	}
	return s.store.TopUp(ctx, userID, amount)
}

func (s *Service) Balance(ctx context.Context, userID string) (*Account, error) {
	return s.store.Get(ctx, userID)
}
