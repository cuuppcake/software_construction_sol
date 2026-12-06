package main

import (
	"log"
	"vyshbuild/internal/api"
	"vyshbuild/internal/store"
)

func main() {
	storage, err := store.NewStorage(api.Env("STORE_DIR", "artifacts"))
	if err != nil {
		log.Fatal(err)
	}
	api.Serve(storage.Handler())
}
