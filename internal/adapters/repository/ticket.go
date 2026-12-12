package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/mikail-tommard/TicketDrop/internal/domain"
)

func (r *Repo) CreateTicket(ctx context.Context, ticket *domain.Ticket) error {
	const query = `
		INSERT INTO tickets (reservation_id)
		VALUES ($1)
		ON CONFLICT (reservation_id) DO NOTHING
	`

	_, err := r.db.ExecContext(ctx, query, ticket.ReservationID())
	return err
}

func (r *Repo) GetTicketByReservationID(ctx context.Context, reservationID string) (*domain.Ticket, error) {
	const query = `
		SELECT id::text, reservation_id::text, issued_at
		FROM tickets
		WHERE reservation_id = $1
	`

	var (
		id                  string
		storedReservationID string
		issuedAt            time.Time
	)
	err := r.db.QueryRowContext(ctx, query, reservationID).Scan(&id, &storedReservationID, &issuedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrTicketNotFound
	}
	if err != nil {
		return nil, err
	}

	return domain.FromStorageTicket(id, storedReservationID, issuedAt), nil
}
