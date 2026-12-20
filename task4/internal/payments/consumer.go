package payments

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/google/uuid"

	"vyshmarket/internal/events"
)

type Consumer struct{ inbox Inbox }

func NewConsumer(inbox Inbox) *Consumer { return &Consumer{inbox: inbox} }

func (c *Consumer) Handle(ctx context.Context, body []byte) error {
	var request events.Request
	if json.Unmarshal(body, &request) != nil {
		return events.ErrInvalid
	}
	if uuid.Validate(request.OrderID) != nil || uuid.Validate(request.MessageID) != nil {
		return events.ErrInvalid
	}
	if strings.TrimSpace(request.UserID) == "" || request.Amount <= 0 {
		return events.ErrInvalid
	}
	return c.inbox.Save(ctx, request)
}
