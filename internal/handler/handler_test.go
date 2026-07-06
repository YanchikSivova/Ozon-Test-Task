package handler

import (
	"Ozon/internal/dto"
	"Ozon/internal/service"
	"Ozon/internal/storage/memory"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateShortURL_Created(t *testing.T) {
	store := memory.New()
	svc := service.New(store)
	h := New(svc)

	reqBody := dto.CreateShortUrlRequest{
		URL: "https://google.com",
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		t.Fatalf("json.Marshal() returned error: %v", err)
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/short",
		bytes.NewReader(body))
	rr := httptest.NewRecorder()
	h.CreateShortURL(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("CreateShortURL() returned unexpected status code: got %v want %v", rr.Code, http.StatusCreated)
	}

	var got dto.CreateShortURLResponse
	err = json.NewDecoder(rr.Body).Decode(&got)
	if err != nil {
		t.Fatalf("json.Decode() returned error: %v", err)
	}
	if got.ShortURL == "" {
		t.Fatalf("CreateShortURL() returned empty short url")
	}
	original, err := store.GetOriginal(context.Background(), got.ShortURL)
	if err != nil {
		t.Fatalf("store.GetOriginal() returned error: %v", err)
	}
	if original != reqBody.URL {
		t.Fatalf("mismatch original and returned: got %v want %v", original, reqBody.URL)
	}
}

func TestCreateShortURL_EmptyURL(t *testing.T) {
	store := memory.New()
	svc := service.New(store)
	h := New(svc)

	reqBody := dto.CreateShortUrlRequest{
		URL: "",
	}
	body, err := json.Marshal(reqBody)
	if err != nil {
		t.Fatalf("json.Marshal() returned error: %v", err)
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/short",
		bytes.NewReader(body))

	rr := httptest.NewRecorder()

	h.CreateShortURL(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("CreateShortURL() returned unexpected status code: got %v want %v", rr.Code, http.StatusBadRequest)
	}
	if rr.Body.String() != "url is required\n" {
		t.Fatalf("unexpencted response body: got %v want %v", rr.Body.String(), "url is required\n")
	}
}

func TestCreateShortURL_InvalidJSON(t *testing.T) {
	store := memory.New()
	svc := service.New(store)
	h := New(svc)
	body := []byte(`{`)
	req := httptest.NewRequest(
		http.MethodPost,
		"/short",
		bytes.NewReader(body))
	rr := httptest.NewRecorder()
	h.CreateShortURL(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("CreateShortURL() returned unexpected status code: got %v want %v", rr.Code, http.StatusBadRequest)
	}
}

func TestGetOriginalURL_OK(t *testing.T) {
	store := memory.New()
	svc := service.New(store)
	h := New(svc)
	want := "https://google.com"

	reqBody := dto.CreateShortUrlRequest{
		URL: want,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		t.Fatalf("json.Marshal() returned error: %v", err)
	}
	createReq := httptest.NewRequest(
		http.MethodPost,
		"/short",
		bytes.NewReader(body))

	createRr := httptest.NewRecorder()

	h.CreateShortURL(createRr, createReq)

	if createRr.Code != http.StatusCreated {
		t.Fatalf("CreateShortURL() returned unexpected status code: got %v want %v", createRr.Code, http.StatusCreated)
	}

	var shortResp dto.CreateShortURLResponse
	if err = json.NewDecoder(createRr.Body).Decode(&shortResp); err != nil {
		t.Fatalf("json.Decode() returned error: %v", err)
	}

	getReq := httptest.NewRequest(
		http.MethodGet,
		"/"+shortResp.ShortURL,
		nil)

	getReq.SetPathValue("short", shortResp.ShortURL)

	getRr := httptest.NewRecorder()

	h.GetOriginalURL(getRr, getReq)

	if getRr.Code != http.StatusOK {
		t.Fatalf("GetOriginalURL() returned unexpected status code: got %v want %v", getRr.Code, http.StatusOK)
	}

	var got dto.GetOriginalResponse
	if err = json.NewDecoder(getRr.Body).Decode(&got); err != nil {
		t.Fatalf("json.Decode() returned error: %v", err)
	}
	if got.URL != want {
		t.Fatalf("mismatch original: got %q want %q", got.URL, want)
	}
}

func TestGetOriginalURL_NotFound(t *testing.T) {
	store := memory.New()
	svc := service.New(store)
	h := New(svc)

	short := "AAAAAAAAAA"

	req := httptest.NewRequest(
		http.MethodGet,
		"/"+short,
		nil)
	req.SetPathValue("short", short)
	getRr := httptest.NewRecorder()
	h.GetOriginalURL(getRr, req)
	if getRr.Code != http.StatusNotFound {
		t.Fatalf("GetOriginalURL() returned unexpected status code: got %v want %v", getRr.Code, http.StatusNotFound)
	}
}

func TestCreateShortURL_EmptyShortURL(t *testing.T) {
	store := memory.New()
	svc := service.New(store)
	h := New(svc)

	req := httptest.NewRequest(
		http.MethodGet,
		"/",
		nil)
	req.SetPathValue("short", "")
	rr := httptest.NewRecorder()
	h.GetOriginalURL(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("GetOriginalURL() returned unexpected status code: got %v want %v", rr.Code, http.StatusBadRequest)
	}
}
