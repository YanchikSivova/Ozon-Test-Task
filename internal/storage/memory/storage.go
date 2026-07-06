package memory

import (
	"Ozon/internal/storage"
	"context"
	"sync"
)

type Storage struct {
	mu sync.RWMutex

	shortToOriginal map[string]string
	originalToShort map[string]string
}

func New() *Storage {
	return &Storage{
		shortToOriginal: make(map[string]string),
		originalToShort: make(map[string]string),
	}
}

func (s *Storage) Save(_ context.Context, short, original string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.shortToOriginal[short] = original
	s.originalToShort[original] = short
	return nil
}

func (s *Storage) GetOriginal(_ context.Context, short string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if res, ok := s.shortToOriginal[short]; ok {
		return res, nil
	}
	return "", storage.ErrNotFound
}

func (s *Storage) GetShort(_ context.Context, original string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if res, ok := s.originalToShort[original]; ok {
		return res, nil
	}
	return "", storage.ErrNotFound
}
