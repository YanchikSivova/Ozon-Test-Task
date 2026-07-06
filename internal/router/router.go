package router

import (
	"Ozon/internal/handler"
	"net/http"
)

func New(h *handler.Handler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /short", h.CreateShortURL)
	mux.HandleFunc("GET /{short}", h.GetOriginalURL)

	return mux
}
