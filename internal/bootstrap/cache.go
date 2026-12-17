package bootstrap

import (
	"log"

	"github.com/Shakirullah01/OnlineExam/config"
	"github.com/Shakirullah01/OnlineExam/internal/storage/cache"
)

func InitCache(cfg *config.Config) *cache.Cache {
	c, err := cache.NewCache(cfg.Redis.Addr())
	if err != nil {
		log.Panicf("redis init error: %v", err)
	}
	return c
}
