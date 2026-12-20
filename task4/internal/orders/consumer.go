package orders

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	"vyshmarket/internal/events"
)

type Consumer struct{ store ResultStore }

func NewConsumer(store ResultStore) *Consumer { return &Consumer{store: store} }

func (c *Consumer) Handle(ctx context.Context, body []byte) error {
	var result events.Result
	if json.Unmarshal(body, &result) != nil || result.Success == nil {
		return events.ErrInvalid
	}
	if uuid.Validate(result.MessageID) != nil || uuid.Validate(result.OrderID) != nil {
		return events.ErrInvalid
	}
	status := Cancelled
	if *result.Success {
		status = Finished
	}
	return c.store.Complete(ctx, result.OrderID, status)
}
