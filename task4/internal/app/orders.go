package app

import (
	"database/sql"

	"vyshmarket/internal/events"
	"vyshmarket/internal/orders"
	"vyshmarket/internal/orders/postgres"
)

func NewOrdersContainer(db *sql.DB) *Container {
	store := postgres.NewStore(db)
	service := orders.NewService(store)
	jobs := messaging(db, events.Requested, events.Completed, orders.NewConsumer(store))

	return &Container{handler: orders.NewHandler(service), jobs: jobs}
}
