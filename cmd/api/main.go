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
	goredis "github.com/redis/go-redis/v9"

	"github.com/mikail-tommard/TicketDrop/internal/adapters/httpapi"
	"github.com/mikail-tommard/TicketDrop/internal/adapters/redis"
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

	redisClient := goredis.NewClient(&goredis.Options{
		Addr:                  "127.0.0.1:6379",
		ContextTimeoutEnabled: true,
	})
	defer redisClient.Close()
	cache := redis.NewConcertCache(redisClient)
	go expireReservations(ctx, repo, cache)

	svc := usecase.NewService(repo, cache)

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

func expireReservations(ctx context.Context, repo *repository.Repo, cache usecase.ConcertCache) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			queryCtx, cancelQuery := context.WithTimeout(ctx, 3*time.Second)
			concertIDs, err := repo.ExpireReservations(queryCtx, 100)
			cancelQuery()
			if err != nil {
				log.Printf("Не удалось очистить просроченные брони: %v", err)
				continue
			}

			for _, id := range concertIDs {
				cacheCtx, cancelCache := context.WithTimeout(ctx, 100*time.Millisecond)
				err := cache.Delete(cacheCtx, id)
				cancelCache()
				if err != nil {
					log.Printf("Ошибка удаления карточки %d из Redis: %v", id, err)
				}
			}
		}
	}
}
