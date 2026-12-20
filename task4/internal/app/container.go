package app

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"

	"vyshmarket/internal/outbox"
	"vyshmarket/internal/rabbit"
)

type Container struct {
	handler http.Handler
	jobs    []func(context.Context)
}

func OpenDatabase() *sql.DB {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	db.SetMaxOpenConns(20)
	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}
	return db
}

func messaging(db *sql.DB, send, receive string, handler rabbit.Handler) []func(context.Context) {
	address := os.Getenv("RABBIT_URL")
	sender := outbox.NewSender(outbox.NewStore(db), rabbit.NewPublisher(address, send))
	return []func(context.Context){
		repeat(sender.SendNext),
		func(ctx context.Context) { rabbit.Listen(ctx, address, receive, handler) },
	}
}

func repeat(next func(context.Context) (bool, error)) func(context.Context) {
	return func(ctx context.Context) {
		for ctx.Err() == nil {
			done, err := next(ctx)
			if err != nil {
				log.Print(err)
				time.Sleep(time.Second)
			} else if !done {
				time.Sleep(150 * time.Millisecond)
			}
		}
	}
}
