package app

import (
	"database/sql"

	"vyshmarket/internal/events"
	"vyshmarket/internal/payments"
	"vyshmarket/internal/payments/postgres"
)

func NewPaymentsContainer(db *sql.DB) *Container {
	store := postgres.NewStore(db)
	service := payments.NewService(store)
	jobs := messaging(db, events.Completed, events.Requested, payments.NewConsumer(store))
	jobs = append(jobs, repeat(store.ProcessNext))
	return &Container{handler: payments.NewHandler(service), jobs: jobs}
}
