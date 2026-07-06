package storage

import (
	"context"
	"errors"
)

type Storage interface {
	Save(ctx context.Context, short, original string) error
	GetOriginal(ctx context.Context, short string) (string, error)
	GetShort(ctx context.Context, original string) (string, error)
}

var ErrNotFound = errors.New("not found")
