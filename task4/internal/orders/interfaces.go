package orders

import "context"

type Repository interface {
	CreateWithOutbox(context.Context, *Order) error
	List(context.Context, string) ([]*Order, error)
	Status(context.Context, string, string) (string, error)
}

type ResultStore interface {
	Complete(ctx context.Context, id, status string) error
}
