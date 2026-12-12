package usecase

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/mikail-tommard/TicketDrop/internal/domain"
)

type Repo interface {
	GetConcertByID(ctx context.Context, id int) (*domain.Concert, error)

	CreateReservation(ctx context.Context, reservation *domain.Reservation, key string) (*domain.Reservation, error)
	GetReservationByID(cxt context.Context, id string) (*domain.Reservation, error)
	UpdateReservationStatus(ctx context.Context, id string, update func(*domain.Reservation) error) error

	CreateTicket(ctx context.Context, ticket *domain.Ticket) error
	GetTicketByReservationID(ctx context.Context, reservationID string) (*domain.Ticket, error)
}

const cacheTimeout = 100 * time.Millisecond

type ConcertCache interface {
	Get(ctx context.Context, id int) (concert *domain.Concert, found bool, err error)
	Set(ctx context.Context, concert *domain.Concert) error
	Delete(ctx context.Context, id int) error
}

type ReservationInput struct {
	ID        string
	ConcertID int
	BuyerID   string
	Status    domain.ReservationStatus
	ExpiresAt time.Time
}

type Service struct {
	repo  Repo
	cache ConcertCache
}

func NewService(repo Repo, cache ConcertCache) *Service {
	return &Service{
		repo:  repo,
		cache: cache,
	}
}

func (s *Service) GetConcertByID(ctx context.Context, id int) (*domain.Concert, error) {
	readCtx, cancelRead := context.WithTimeout(ctx, cacheTimeout)
	cached, found, err := s.cache.Get(readCtx, id)
	cancelRead()

	if err == nil && found {
		return cached, nil
	}

	if err != nil {
		log.Printf("Ошибка чтения карточки %d из Redis: %v", id, err)
	} else {
		log.Printf("Карточка %d отсутствует в кэше", id)
	}

	concert, err := s.repo.GetConcertByID(ctx, id)
	if err != nil {
		return nil, err
	}

	writeCtx, cancelWrite := context.WithTimeout(ctx, cacheTimeout)
	defer cancelWrite()

	if err := s.cache.Set(writeCtx, concert); err != nil {
		log.Printf("Ошибка записи карточки %d в Redis: %v", id, err)
	}

	return concert, nil
}

func (s *Service) CreateReservation(ctx context.Context, reservation ReservationInput, key string) (*domain.Reservation, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, domain.ErrKey
	}

	reservation.ExpiresAt = time.Now().Add(2 * time.Minute)

	booking, err := domain.NewReservation("", reservation.BuyerID, reservation.ConcertID, reservation.ExpiresAt)
	if err != nil {
		return nil, err
	}

	res, err := s.repo.CreateReservation(ctx, booking, key)
	if err != nil {
		return nil, err
	}

	deleteCtx, cancelDelete := context.WithTimeout(ctx, cacheTimeout)
	defer cancelDelete()

	concertID := res.ConcertID()
	if err := s.cache.Delete(deleteCtx, concertID); err != nil {
		log.Printf("Ошибка удаления карточки %d из Redis: %v", concertID, err)
	}

	return res, nil
}

func (s *Service) GetReservation(ctx context.Context, id, buyerID string) (*domain.Reservation, error) {
	reservation, err := s.repo.GetReservationByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if reservation.BuyerID() != buyerID {
		return nil, domain.ErrReservationNotFound
	}
	if reservation.Status() == domain.ReservationHeld && !time.Now().Before(reservation.ExpiresAt()) {
		reservation.SetStatus(domain.ReservationExpired)
	}
	return reservation, nil
}

func (s *Service) ConfirmReservation(ctx context.Context, id, buyerID string) error {
	return s.repo.UpdateReservationStatus(ctx, id, func(reservation *domain.Reservation) error {
		if reservation.BuyerID() != buyerID {
			return domain.ErrReservationNotFound
		}
		return reservation.Confirm(time.Now())
	})
}

func (s *Service) CreateTicket(ctx context.Context, reservationID string) error {
	ticket := domain.NewTicket("", reservationID, time.Time{})

	return s.repo.CreateTicket(ctx, ticket)
}
