package cache

import (
	"context"

	"github.com/redis/go-redis/v9"
)

type Cache struct {
	db *redis.Client
}

func NewCache(addr string) (*Cache, error) {
	db := redis.NewClient(&redis.Options{Addr: addr})
	if err := db.Ping(context.Background()).Err(); err != nil {
		return nil, err
	}
	return &Cache{db: db}, nil
}
