package postgres

import (
	"Ozon/internal/storage"
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

func InitDB(connStr string) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := pgxpool.New(ctx, connStr)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(ctx); err != nil {
		return nil, err
	}
	return db, nil
}

type Storage struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Storage {
	return &Storage{db: db}
}

func (s *Storage) GetOriginal(ctx context.Context, short string) (string, error) {
	var original string
	err := s.db.QueryRow(ctx, "SELECT original FROM urls WHERE short = $1", short).Scan(&original)

	if errors.Is(err, pgx.ErrNoRows) {
		return "", storage.ErrNotFound
	}
	return original, err
}

func (s *Storage) GetShort(ctx context.Context, original string) (string, error) {
	var short string
	err := s.db.QueryRow(ctx, "SELECT short FROM urls WHERE original = $1", original).Scan(&short)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", storage.ErrNotFound
	}
	return short, err
}

func (s *Storage) Save(ctx context.Context, short string, original string) error {
	_, err := s.db.Exec(ctx, "INSERT INTO urls (short, original) VALUES ($1, $2)", short, original)
	return err
}
