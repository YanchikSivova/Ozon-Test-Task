package service

import (
	"Ozon/internal/storage"
	"context"
	"testing"
)

type fakeStorage struct {
	shortToOriginal map[string]string
	originalToShort map[string]string
}

func NewFakeStorage() *fakeStorage {
	return &fakeStorage{
		shortToOriginal: map[string]string{},
		originalToShort: map[string]string{},
	}
}

func (f *fakeStorage) Save(_ context.Context, short, original string) error {
	f.shortToOriginal[short] = original
	f.originalToShort[original] = short
	return nil
}

func (f *fakeStorage) GetOriginal(_ context.Context, short string) (string, error) {
	if v, ok := f.shortToOriginal[short]; ok {
		return v, nil
	}
	return "", storage.ErrNotFound

}

func (f *fakeStorage) GetShort(_ context.Context, original string) (string, error) {
	if v, ok := f.originalToShort[original]; ok {
		return v, nil
	}
	return "", storage.ErrNotFound
}

func TestCreateShortURL_New(t *testing.T) {
	store := NewFakeStorage()
	s := New(store)
	ctx := context.Background()
	url := "https://google.com"

	short, err := s.CreateShortURL(ctx, url)
	if err != nil {
		t.Fatalf("CreateShortURL() returned unexpected error: %s", err)
	}
	if short == "" {
		t.Fatalf("CreateShortURL() returned empty short url")
	}
	got, _ := s.GetOriginal(ctx, short)
	if got != url {
		t.Fatalf("GetOriginal() returned unexpected url: got %q, want %q", got, url)
	}
}

func TestCreateShortURL_Existing(t *testing.T) {
	store := NewFakeStorage()
	s := New(store)
	ctx := context.Background()
	url := "https://google.com"
	short1, _ := s.CreateShortURL(ctx, url)
	short2, _ := s.CreateShortURL(ctx, url)
	if short1 != short2 {
		t.Fatalf("CreateShortURL() expected same short: got %q and %q", short1, short2)
	}
}

func TestGetOriginal(t *testing.T) {
	store := NewFakeStorage()
	s := New(store)
	ctx := context.Background()
	url := "https://google.com"

	short, _ := s.CreateShortURL(ctx, url)
	got, err := s.GetOriginal(ctx, short)
	if err != nil {
		t.Fatalf("GetOriginal() returned unexpected error: %s", err)
	}
	if got != url {
		t.Fatalf("GetOriginal() returned unexpected url: got %q, want %q", got, url)
	}
}

func TestCreateShortURL_Collision(t *testing.T) {
	store := NewFakeStorage()
	ctx := context.Background()
	err := store.Save(ctx, "AAAAAAAAAA", "https://already.com")
	if err != nil {
		t.Fatalf("Save() returned unexpected error: %v", err)
	}
	s := New(store)
	calls := 0
	s.generator = func() (string, error) {
		calls++
		if calls == 1 {
			return "AAAAAAAAAA", nil
		}
		return "BBBBBBBBBB", nil
	}
	short, err := s.CreateShortURL(ctx, "https://google.com")
	if err != nil {
		t.Fatalf("CreateShortURL() returned unexpected error: %v", err)
	}
	if short != "BBBBBBBBBB" {
		t.Fatalf("CreateShortURL() returned unexpected short: got %q, want %q", short, "BBBBBBBBBB")
	}
	if calls != 2 {
		t.Fatalf("CreateShortURL() expected collision calls: got %d, want %d", calls, 2)
	}
}
