package app

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"
)

func CheckHealth() {
	if len(os.Args) != 2 || os.Args[1] != "check" {
		return
	}
	client := http.Client{Timeout: time.Second}
	response, err := client.Get("http://127.0.0.1:8080/health")
	if err != nil {
		os.Exit(1)
	}
	response.Body.Close()
	if response.StatusCode != 200 {
		os.Exit(1)
	}
	os.Exit(0)
}

func (c *Container) Run() {
	for _, job := range c.jobs {
		go job(context.Background())
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	mux.Handle("/", c.handler)
	server := http.Server{Addr: ":8080", Handler: mux, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second}
	log.Fatal(server.ListenAndServe())
}
