package events

import "errors"

const Completed = "payment.result"

var ErrInvalid = errors.New("некорректное сообщение")

type Result struct {
	MessageID string `json:"message_id"`
	OrderID   string `json:"order_id"`
	Success   *bool  `json:"success"`
}
