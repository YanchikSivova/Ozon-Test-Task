package service

import (
	"Ozon/internal/storage"
	"Ozon/pkg/generator"
	"context"
	"errors"
)

const maxGenerateAttempts = 10

type Service struct {
	storage   storage.Storage
	generator func() (string, error)
}

func New(storage storage.Storage) *Service {
	return &Service{
		storage:   storage,
		generator: generator.Generate,
	}
}

func (s *Service) CreateShortURL(ctx context.Context, original string) (string, error) {
	short, err := s.storage.GetShort(ctx, original)
	if err == nil {
		return short, nil
	}
	if !errors.Is(err, storage.ErrNotFound) {
		return "", err
	}
	for i := 0; i < maxGenerateAttempts; i++ {
		short, err := s.generator()
		if err != nil {
			return "", err
		}
		_, err = s.storage.GetOriginal(ctx, short)
		if err == nil {
			continue
		}
		if !errors.Is(err, storage.ErrNotFound) {
			return "", err
		}

		if err = s.storage.Save(ctx, short, original); err != nil {
			return "", err
		}
		return short, nil

	}
	return "", errors.New("failed to generate unique short url")
}

func (s *Service) GetOriginal(ctx context.Context, short string) (string, error) {
	return s.storage.GetOriginal(ctx, short)
}
