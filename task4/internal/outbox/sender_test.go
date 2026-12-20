package outbox_test

import (
	"context"
	"errors"
	"testing"

	"vyshmarket/internal/outbox"
)

type FakeStore struct{ sent string }

func (f *FakeStore) Next(context.Context) (string, []byte, error) {
	return "1", []byte("заказ"), nil
}
func (f *FakeStore) MarkSent(_ context.Context, id string) error { f.sent = id; return nil }

type FakePublisher struct{ err error }

func (f *FakePublisher) Publish(context.Context, string, []byte) error { return f.err }

func TestRetryAfterBrokerFailure(t *testing.T) {
	store := &FakeStore{}
	publisher := &FakePublisher{err: errors.New("очередь недоступна")}
	sender := outbox.NewSender(store, publisher)
	if _, err := sender.SendNext(t.Context()); err == nil || store.sent != "" {
		t.Fatal("сообщение отмечено до подтверждения")
	}
	publisher.err = nil
	if _, err := sender.SendNext(t.Context()); err != nil || store.sent != "1" {
		t.Fatal("повторная отправка не удалась")
	}
}
