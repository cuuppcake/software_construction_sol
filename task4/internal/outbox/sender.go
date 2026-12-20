package outbox

import "context"

type Sender struct {
	store     Storage
	publisher Publisher
}

func NewSender(store Storage, publisher Publisher) *Sender {
	return &Sender{store: store, publisher: publisher}
}

func (s *Sender) SendNext(ctx context.Context) (bool, error) {
	id, body, err := s.store.Next(ctx)
	if err != nil || id == "" {
		return false, err
	}
	if err = s.publisher.Publish(ctx, id, body); err != nil {
		return false, err
	}
	return true, s.store.MarkSent(ctx, id)
}
