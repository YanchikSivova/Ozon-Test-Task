package memory

import (
	"Ozon/internal/storage"
	"context"
	"errors"
	"testing"
)

func TestSaveAndGetOriginal(t *testing.T) {
	store := New()
	ctx := context.Background()

	short := "Abcde12345"
	original := "https://google.com"

	err := store.Save(ctx, short, original)
	if err != nil {
		t.Fatalf("Save() returned error: %v", err)
	}

	gotOriginal, err := store.GetOriginal(ctx, short)
	if err != nil {
		t.Fatalf("GetOriginal() returned error: %v", err)
	}

	if gotOriginal != original {
		t.Fatalf("GetOriginal() returned unexpected value: got %q want %q", gotOriginal, original)
	}
}

func TestSaveAndGetShort(t *testing.T) {
	store := New()
	ctx := context.Background()

	short := "Abcde12345"
	original := "https://google.com"

	err := store.Save(ctx, short, original)
	if err != nil {
		t.Fatalf("Save() returned error: %v", err)
	}

	gotShort, err := store.GetShort(ctx, original)
	if err != nil {
		t.Fatalf("GetShort() returned error: %v", err)
	}

	if gotShort != short {
		t.Fatalf("GetShort() returned unexpected value: got %q want %q", gotShort, short)
	}
}

func TestGetOriginal_NotFound(t *testing.T) {
	store := New()
	ctx := context.Background()

	_, err := store.GetOriginal(ctx, "abcdefghij")
	if !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("GetOriginal() returned unexpected error: got %v want %v", err, storage.ErrNotFound)
	}
}

func TestGetShort_NotFound(t *testing.T) {
	store := New()
	ctx := context.Background()

	_, err := store.GetShort(ctx, "https://google.com")
	if !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("GetShort() returned unexpected error: got %v want %v", err, storage.ErrNotFound)
	}
}
