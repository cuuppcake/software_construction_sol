package main

import (
	"log"
	"time"
	"vyshbuild/internal/analyze"
	"vyshbuild/internal/api"
	"vyshbuild/internal/journal"
	"vyshbuild/internal/store"
)

func main() {
	repo, err := journal.NewRepository(api.Env("REPORT_DB", "reports.db"))
	if err != nil {
		log.Fatal(err)
	}
	defer repo.Close()
	client := store.NewClient(api.Env("STORE_URL", "http://store:8080"), 5*time.Second)
	api.Serve(analyze.NewService(repo, client).Handler())
}
