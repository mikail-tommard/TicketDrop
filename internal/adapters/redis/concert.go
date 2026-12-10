package redis

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/mikail-tommard/TicketDrop/internal/domain"
	goredis "github.com/redis/go-redis/v9"
)

type ConcertCache struct {
	client *goredis.Client
}

const concertTTL = 15 * time.Second

func NewConcertCache(client *goredis.Client) *ConcertCache {
	return &ConcertCache{
		client: client,
	}
}

type cachedConcecrt struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Capacity    int    `json:"capacity"`
	Available   int    `json:"available"`
}

func concertKey(id int) string {
	return "concert:v1:" + strconv.Itoa(id)
}

func (c *ConcertCache) Get(ctx context.Context, id int) (*domain.Concert, bool, error) {
	data, err := c.client.Get(ctx, concertKey(id)).Result()
	if errors.Is(err, goredis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	var cached cachedConcecrt
	if err := json.Unmarshal([]byte(data), &cached); err != nil {
		return nil, false, err
	}

	concert := domain.FromStorage(
		cached.ID, cached.Capacity, cached.Available, cached.Title, cached.Description,
	)
	return concert, true, nil
}

func (c *ConcertCache) Set(ctx context.Context, concert *domain.Concert) error {
	cached := cachedConcecrt{
		ID:          concert.ID(),
		Title:       concert.Title(),
		Description: concert.Desc(),
		Capacity:    concert.Capacity(),
		Available:   concert.Available(),
	}

	data, err := json.Marshal(cached)
	if err != nil {
		return err
	}

	return c.client.Set(ctx, concertKey(cached.ID), data, concertTTL).Err()
}

func (c *ConcertCache) Delete(ctx context.Context, id int) error {
	return c.client.Del(ctx, concertKey(id)).Err()
}
