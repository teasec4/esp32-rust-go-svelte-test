package main

import (
	"log"
	"net/http"
	"server/internal/handler"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/command", handler.HandleCommand)
	mux.HandleFunc("/api/poll", handler.HandlePoll)

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", handler.Cors(mux)))
}
