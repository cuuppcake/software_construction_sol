package outbox

import "context"

type Storage interface {
	Next(context.Context) (string, []byte, error)
	MarkSent(context.Context, string) error
}

type Publisher interface {
	Publish(context.Context, string, []byte) error
}
