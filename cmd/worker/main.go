package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/url"
	"time"

	_ "github.com/lib/pq"

	"github.com/mikail-tommard/TicketDrop/internal/platform/config"
	"github.com/segmentio/kafka-go"
)

func main() {
	write := kafka.Writer{
		Addr:         kafka.TCP("localhost:9092"),
		Topic:        "reservation.confirmed.v1",
		Balancer:     &kafka.Hash{},
		RequiredAcks: kafka.RequireAll,
		Async:        false,
		BatchSize:    1,
	}
	defer write.Close()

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

	runPublisher(context.Background(), db, &write)
}

func publishOne(ctx context.Context, db *sql.DB, write *kafka.Writer) error {
	var id string
	var reservationID string
	var payload []byte

	err := db.QueryRowContext(ctx, `
		SELECT id, payload->>'reservation_id', payload
		FROM outbox
		WHERE published_at IS NULL
		ORDER BY created_at, id
		LIMIT 1
	`).Scan(&id, &reservationID, &payload)
	if err != nil {
		return err
	}

	err = write.WriteMessages(ctx, kafka.Message{
		Key:   []byte(reservationID),
		Value: payload,
	})
	if err != nil {
		return err
	}

	_, err = db.ExecContext(ctx, `
		UPDATE outbox
		SET published_at = NOW()
		WHERE id = $1 AND published_at IS NULL
	`, id)

	return err
}

func runPublisher(ctx context.Context, db *sql.DB, write *kafka.Writer) {
	for {
		if ctx.Err() != nil {
			return
		}

		err := publishOne(ctx, db, write)
		if errors.Is(err, sql.ErrNoRows) {
			time.Sleep(time.Second)
			continue
		}

		if err != nil {
			log.Println("publish error:", err)

			time.Sleep(3 * time.Second)
			continue
		}

		log.Println("event published successfully")
	}
}
