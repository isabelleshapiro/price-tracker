package main

import (
	"log"
	"net/http"

	"price-tracker/checker"
	"price-tracker/db"
	"price-tracker/handlers"

	"github.com/rs/cors"
)

func main() {
	db.Init("./price_tracker.db")

	// start the background daily price checker
	checker.Start()

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/items", handlers.AddItem)
	mux.HandleFunc("GET /api/items", handlers.GetItems)
	mux.HandleFunc("GET /api/items/{id}/history", handlers.GetPriceHistory)
	mux.HandleFunc("DELETE /api/items/{id}", handlers.DeleteItem)

	// allow the React dev server (localhost:3000) to call our API
	c := cors.New(cors.Options{
		AllowedOrigins: []string{"http://localhost:3000", "http://localhost:5173"},
		AllowedMethods: []string{"GET", "POST", "DELETE"},
		AllowedHeaders: []string{"Content-Type"},
	})

	log.Println("Backend running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", c.Handler(mux)))
}
