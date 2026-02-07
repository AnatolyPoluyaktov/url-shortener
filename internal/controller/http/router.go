package http

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(usecase URLUseCase) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.URLFormat)

	r.Mount("/api/url", UrlRouter(usecase))
	return r
}

func UrlRouter(usecase URLUseCase) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middleware.URLFormat)
	url_handler := NewURLHandler(usecase)
	r.Post("/", url_handler.ShortenURL)
	r.Get("/{alias}", url_handler.GetOriginalURL)
	return r
}
