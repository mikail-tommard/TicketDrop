package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"net/url"
	"time"

	_ "github.com/lib/pq"

	"github.com/mikail-tommard/TicketDrop/internal/adapters/httpapi"
	"github.com/mikail-tommard/TicketDrop/internal/adapters/repository"
	"github.com/mikail-tommard/TicketDrop/internal/platform/config"
	"github.com/mikail-tommard/TicketDrop/internal/usecase"
)

func main() {
	cfg := config.New()

	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(cfg.DBUser, cfg.DBPassword),
		Host:     "localhost:5433",
		Path:     "/" + cfg.DB,
		RawQuery: "sslmode=disable",
	}
	db, err := sql.Open("postgres", dsn.String())
	if err != nil {
		log.Fatalf("error DB: %v", err)
	}

	repo := repository.NewDB(db)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go expireReservations(ctx, repo)

	svc := usecase.NewService(repo)

	api := httpapi.New(svc, map[string]string{
		cfg.TicketDropBuyerToken: "buyer-1",
	})

	server := &http.Server{
		Addr:              ":8080",
		Handler:           api.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Server is starting in port: %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func expireReservations(ctx context.Context, repo *repository.Repo) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			queryCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
			err := repo.ExpireReservations(queryCtx, 100)
			cancel()
			if err != nil {
				log.Printf("Не удалось очистить просроченные брони: %v", err)
			}
		}
	}
}
