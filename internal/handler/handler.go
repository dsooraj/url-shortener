package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/dsooraj/url-shortener/internal/config"
	"github.com/dsooraj/url-shortener/internal/model"
	"github.com/dsooraj/url-shortener/internal/store"
	"github.com/dsooraj/url-shortener/internal/utils"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	store store.Store
	cfg   *config.Config
}

func NewHandler(store store.Store, cfg *config.Config) *Handler {
	return &Handler{
		store: store,
		cfg:   cfg,
	}
}

type CreateRequest struct {
	URL string `json:"url"`
}

type CreateResponse struct {
	ShortURL    string `json:"short_url"`
	ID          string `json:"id"`
	OriginalURL string `json:"original_url"`
}

func (h *Handler) CreateShortURL(w http.ResponseWriter, r *http.Request) {
	var req CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.URL == "" {
		http.Error(w, "URL is required", http.StatusBadRequest)
		return
	}

	id, err := utils.GenerateID()
	if err != nil {
		http.Error(w, "Failed to generate ID", http.StatusInternalServerError)
		return
	}

	shortURL := model.ShortURL{
		ID:        id,
		Original:  req.URL,
		CreatedAt: time.Now(),
	}

	if err := h.store.Save(r.Context(), shortURL); err != nil {
		http.Error(w, "Failed to save URL", http.StatusInternalServerError)
		return
	}

	host := fmt.Sprintf("http://localhost:%s", h.cfg.Port)
	// In production, you'd use a configured public host variable.

	resp := CreateResponse{
		ShortURL:    fmt.Sprintf("%s/%s", host, id),
		ID:          id,
		OriginalURL: shortURL.Original,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		http.Error(w, "ID required", http.StatusBadRequest)
		return
	}

	shortURL, err := h.store.Get(r.Context(), id)
	if err != nil {
		if err == store.ErrNotFound {
			http.Error(w, "URL not found", http.StatusNotFound)
		} else {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, shortURL.Original, http.StatusFound) // 302 Found
}
