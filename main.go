package main

import (
	"log"
	"net/http"

	"amjhub/backend"
)

func main() {
	mux := http.NewServeMux()

	// Serve static assets (CSS, JS, images)
	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Page routes
	mux.HandleFunc("/", backend.HomeHandler)

	// Form submission route
	mux.HandleFunc("/contact", backend.ContactHandler)

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	log.Println("🎬 AMJ HUB server starting on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
