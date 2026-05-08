package main

import (
	"net/http"
	"log"
	"avalon-backend/games"
)

func main() {
	hub := games.NewHub()

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		games.HandleWS(hub, w, r)
	})

	log.Println("Server starting on :8000...")
	if err := http.ListenAndServe(":8000", nil); err != nil {
		log.Fatal(err)
	}
}