package main

import (
	"log"
	"net/http"

	"github.com/dsooraj/url-shortener/internal/config"
	"github.com/dsooraj/url-shortener/internal/handler"
	"github.com/dsooraj/url-shortener/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	cfg := config.LoadConfig()

	// Initialize Store
	st, err := store.NewStore(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize store: %v", err)
	}
	defer st.Close()

	// Initialize Handler
	h := handler.NewHandler(st, cfg)

	// Router setup
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Post("/shorten", h.CreateShortURL)
	r.Get("/{id}", h.Redirect)

	log.Printf("Starting server on port %s with DB_TYPE=%s", cfg.Port, cfg.DBType)
	if err := http.ListenAndServe(":"+cfg.Port, r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
