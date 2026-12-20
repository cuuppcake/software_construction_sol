package orders

import (
	"errors"
	"strings"

	"github.com/google/uuid"
)

const (
	New       = "NEW"
	Finished  = "FINISHED"
	Cancelled = "CANCELLED"
)

var (
	ErrInvalid = errors.New("проверьте пользователя, описание и сумму заказа")
	ErrMissing = errors.New("заказ не найден")
)

type Order struct {
	id          string
	userID      string
	amount      int64
	description string
	status      string
}

func NewOrder(userID string, amount int64, description string) (*Order, error) {
	if strings.ContainsRune(description, 0) {
		return nil, ErrInvalid
	}
	if strings.TrimSpace(userID) == "" || amount <= 0 {
		return nil, ErrInvalid
	}
	return RestoreOrder(uuid.NewString(), userID, amount, description, New), nil
}

func RestoreOrder(id, userID string, amount int64, description, status string) *Order {
	return &Order{id: id, userID: userID, amount: amount, description: description, status: status}
}

func (o *Order) ID() string          { return o.id }
func (o *Order) UserID() string      { return o.userID }
func (o *Order) Amount() int64       { return o.amount }
func (o *Order) Description() string { return o.description }
func (o *Order) Status() string      { return o.status }
