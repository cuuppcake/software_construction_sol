package payments

import (
	"context"

	"vyshmarket/internal/events"
)

type Accounts interface {
	Create(context.Context, string) error
	TopUp(context.Context, string, int64) (*Account, error)
	Get(context.Context, string) (*Account, error)
}

type Inbox interface {
	Save(context.Context, events.Request) error
}

type Processor interface {
	ProcessNext(context.Context) (bool, error)
}
