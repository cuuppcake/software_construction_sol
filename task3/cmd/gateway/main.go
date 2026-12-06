package main

import (
	"log"
	"time"
	"vyshbuild/internal/api"
	"vyshbuild/internal/gateway"
	"vyshbuild/internal/journal"
	"vyshbuild/internal/store"
)

func main() {
	files := store.NewClient(api.Env("STORE_URL", "http://store:8080"), 8*time.Second)
	analysis := gateway.NewAnalysisClient(api.Env("ANALYZE_URL", "http://analyze:8080"), 15*time.Second)
	repo, err := journal.NewRepository(api.Env("SUBMISSION_DB", "submissions.db"))
	if err != nil {
		log.Fatal(err)
	}
	defer repo.Close()
	api.Serve(gateway.NewGateway(files, analysis, repo).Handler())
}
