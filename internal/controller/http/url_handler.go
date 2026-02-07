package http

import (
	"context"
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"net/http"
)

type URLUseCase interface {
	ShortenURL(ctx context.Context, url string) (string, error)
	GetOriginalURL(ctx context.Context, alias string) (string, error)
}
type URLHandler struct {
	usecase URLUseCase
}

func NewURLHandler(usecase URLUseCase) *URLHandler {
	return &URLHandler{usecase: usecase}

}

func (h *URLHandler) ShortenURL(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	alias, err := h.usecase.ShortenURL(ctx, req.URL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"alias": alias})

}

func (h *URLHandler) GetOriginalURL(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	alias := chi.URLParam(r, "alias")
	if alias == "" {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	url, err := h.usecase.GetOriginalURL(ctx, alias)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"url": url})
}
