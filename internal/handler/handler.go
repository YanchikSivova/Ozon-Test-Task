package handler

import (
	"Ozon/internal/dto"
	"Ozon/internal/service"
	"Ozon/internal/storage"
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

type Handler struct {
	serv *service.Service
}

func New(serv *service.Service) *Handler {
	return &Handler{
		serv: serv}
}

func (h *Handler) CreateShortURL(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateShortUrlRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if req.URL == "" {
		http.Error(w, "url is required", http.StatusBadRequest)
		return
	}
	short, err := h.serv.CreateShortURL(r.Context(), req.URL)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err = json.NewEncoder(w).Encode(dto.CreateShortURLResponse{
		ShortURL: short,
	}); err != nil {
		log.Println("error encoding response:", err)
	}
}

func (h *Handler) GetOriginalURL(w http.ResponseWriter, r *http.Request) {
	short := r.PathValue("short")
	if short == "" {
		http.Error(w, "invalid short", http.StatusBadRequest)
		return
	}
	url, err := h.serv.GetOriginal(r.Context(), short)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, "internal error", http.StatusInternalServerError)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err = json.NewEncoder(w).Encode(dto.GetOriginalResponse{
		URL: url,
	}); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
}
