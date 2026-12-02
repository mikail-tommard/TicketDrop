package domain

import "time"

type ReservationStatus string

const (
	ReservationHeld      ReservationStatus = "held"
	ReservationConfirmed ReservationStatus = "confirmed"
	ReservationExpired   ReservationStatus = "expired"
)

type Reservation struct {
	id        string
	concertID int
	buyerID   string
	status    ReservationStatus
	expiresAt time.Time
}

func NewReservation(id, buyerID string, concertID int, expiresAt time.Time) (*Reservation, error) {
	return &Reservation{
		id:        id,
		buyerID:   buyerID,
		concertID: concertID,
		status:    ReservationHeld,
		expiresAt: expiresAt,
	}, nil
}

func FromStorageReservation(id, buyerID string, status ReservationStatus, concertID int, expiresAt time.Time) *Reservation {
	return &Reservation{
		id:        id,
		buyerID:   buyerID,
		concertID: concertID,
		status:    status,
		expiresAt: expiresAt,
	}
}

func (r *Reservation) ID() string {
	return r.id
}
func (r *Reservation) BuyerID() string {
	return r.buyerID
}
func (r *Reservation) ConcertID() int {
	return r.concertID
}
func (r *Reservation) Status() ReservationStatus {
	return r.status
}
func (r *Reservation) SetStatus(status ReservationStatus) {
	r.status = status
}
func (r *Reservation) ExpiresAt() time.Time {
	return r.expiresAt
}

func (r *Reservation) Confirm(now time.Time) error {
	if r.Status() == ReservationConfirmed {
		return nil
	}
	if r.Status() == ReservationExpired || !now.Before(r.ExpiresAt()) {
		return ErrReservationExpired
	}
	r.SetStatus(ReservationConfirmed)
	return nil
}
