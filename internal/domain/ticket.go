package domain

import "time"

type Ticket struct {
	id            string
	reservationID string
	issuedAt      time.Time
}

func NewTicket(id, reservationID string, issuedAt time.Time) *Ticket {
	return &Ticket{
		id:            id,
		reservationID: reservationID,
		issuedAt:      issuedAt,
	}
}

func FromStorageTicket(id, reservationID string, issuedAt time.Time) *Ticket {
	return &Ticket{
		id:            id,
		reservationID: reservationID,
		issuedAt:      issuedAt,
	}
}

func (t *Ticket) ID() string {
	return t.id
}
func (t *Ticket) ReservationID() string {
	return t.reservationID
}
func (t *Ticket) IssuedAt() time.Time {
	return t.issuedAt
}
