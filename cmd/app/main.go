package main

import (
	"Ozon/internal/config"
	"Ozon/internal/handler"
	"Ozon/internal/router"
	"Ozon/internal/service"
	"Ozon/internal/storage"
	"Ozon/internal/storage/memory"
	"Ozon/internal/storage/postgres"
	"Ozon/migrations"
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	storageType := flag.String("storage", "memory", "storage type: postgres or memory")
	flag.Parse()
	cfg := config.Load()

	var store storage.Storage
	switch *storageType {
	case "memory":
		store = memory.New()
	case "postgres":
		err := migrations.RunMigrations(cfg.DatabaseURL)
		if err != nil {
			log.Fatalf("failed to run migrations: %v", err)
		}

		db, err := postgres.InitDB(cfg.DatabaseURL)
		if err != nil {
			log.Fatalf("failed to connect to postgres: %v", err)
		}

		defer db.Close()

		store = postgres.New(db)
	default:
		log.Fatalf("unsupported storage type: %s", *storageType)
	}

	svc := service.New(store)
	hand := handler.New(svc)
	r := router.New(hand)

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}
	go func() {
		log.Println("Server started on port", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Shutdown error: %v", err)
	}
	log.Println("Server gracefully stopped")
}
