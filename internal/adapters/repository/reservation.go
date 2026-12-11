package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/mikail-tommard/TicketDrop/internal/domain"
)

func (r *Repo) CreateReservation(ctx context.Context, reservation *domain.Reservation, key string) (*domain.Reservation, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var (
		id        string
		buyerID   string
		concertID int
		status    domain.ReservationStatus
		expiresAt time.Time
	)

	err = tx.QueryRowContext(ctx, `
		INSERT INTO reservations (concert_id, buyer_id, key, status, expires_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (buyer_id, key) DO NOTHING
		RETURNING id::text, buyer_id, concert_id, status, expires_at
	`, reservation.ConcertID(), reservation.BuyerID(), key, reservation.Status(), reservation.ExpiresAt()).Scan(&id, &buyerID, &concertID, &status, &expiresAt)

	if errors.Is(err, sql.ErrNoRows) {
		err = tx.QueryRowContext(ctx, `
        SELECT id::text, buyer_id, concert_id, status, expires_at
        FROM reservations
        WHERE buyer_id = $1 AND key = $2
    `, reservation.BuyerID(), key).
			Scan(&id, &buyerID, &concertID, &status, &expiresAt)
		if err != nil {
			return nil, err
		}

		if concertID != reservation.ConcertID() {
			return nil, domain.ErrAlreadyBookerd
		}

		return domain.FromStorageReservation(
			id, buyerID, status, concertID, expiresAt,
		), nil
	}
	if err != nil {
		return nil, err
	}

	results, err := tx.ExecContext(ctx, `
		UPDATE concerts
		SET available = available - 1
		WHERE id = $1 AND available > 0
	`, reservation.ConcertID())
	if err != nil {
		return nil, err
	}

	affected, err := results.RowsAffected()
	if err != nil {
		return nil, err
	}

	if affected == 0 {
		return nil, domain.ErrSoldOut
	}

	return domain.FromStorageReservation(id, buyerID, status, concertID, expiresAt), tx.Commit()
}

func (r *Repo) GetReservationByID(ctx context.Context, id string) (*domain.Reservation, error) {
	return scanReservation(r.db.QueryRowContext(ctx, selectReservationByID, id))
}

const selectReservationByID = `
	SELECT id, concert_id, buyer_id, status, expires_at
	FROM reservations
	WHERE id = $1
`

// UpdateReservationStatus runs update with the reservation row locked.
func (r *Repo) UpdateReservationStatus(ctx context.Context, id string, update func(*domain.Reservation) error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	reservation, err := scanReservation(tx.QueryRowContext(ctx, selectReservationByID+" FOR UPDATE", id))
	if err != nil {
		return err
	}

	previousStatus := reservation.Status()
	if err := update(reservation); err != nil {
		return err
	}

	newStatus := reservation.Status()
	if newStatus != previousStatus {
		_, err := tx.ExecContext(ctx,
			`UPDATE reservations SET status = $1 WHERE id = $2`,
			newStatus, id,
		)
		if err != nil {
			return err
		}
	}

	if previousStatus == domain.ReservationHeld && newStatus == domain.ReservationConfirmed {
		_, err := tx.ExecContext(ctx, `
			WITH event AS (
				SELECT gen_random_uuid() as id, statement_timestamp() AS occurred_at
			)
			INSERT INTO outbox (id, event_type, payload, created_at)
			SELECT
				event.id,
				'reservation.confirmed.v1',
				json_build_object(
					'event_id', event.id,
					'reservation_id', $1::uuid,
					'concert_id', $2::integer,
					'occurred_at', event.occurred_at,
					'version', 1
					),
					event.occurred_at
			FROM event
		`, reservation.ID(), reservation.ConcertID())
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *Repo) ExpireReservations(ctx context.Context, limit int) ([]int, error) {
	const query = `
		WITH candidates AS (
			SELECT id
			FROM reservations
			WHERE status = 'held' AND expires_at <= now()
			ORDER BY expires_at, id
			LIMIT $1
			FOR UPDATE SKIP LOCKED
		),
		expired AS (
			UPDATE reservations AS r
			SET status = 'expired'
			FROM candidates AS c
			WHERE r.id = c.id
			RETURNING r.concert_id
		),
		returned_seats AS (
			SELECT concert_id, COUNT(*) AS seats
			FROM expired
			GROUP BY concert_id
		)
		UPDATE concerts AS c
		SET available = c.available + s.seats
		FROM returned_seats AS s
		WHERE c.id = s.concert_id
		RETURNING c.id
	`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var concertIDs []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		concertIDs = append(concertIDs, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return concertIDs, nil
}

func scanReservation(row *sql.Row) (*domain.Reservation, error) {
	var (
		rId       string
		concertId int
		buyerId   string
		status    domain.ReservationStatus
		expiresAt time.Time
	)

	err := row.Scan(&rId, &concertId, &buyerId, &status, &expiresAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrReservationNotFound
		}
		return nil, err
	}
	return domain.FromStorageReservation(rId, buyerId, status, concertId, expiresAt), nil
}
