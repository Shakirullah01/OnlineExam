package bootstrap

import (
	"context"
	"log"

	"github.com/Shakirullah01/OnlineExam/config"
	"github.com/Shakirullah01/OnlineExam/internal/storage/resultstorage"
)

func InitResultStorage(cfg *config.Config) *resultstorage.Storage {
	storage, err := resultstorage.New(context.Background(), cfg.Database.DSN())
	if err != nil {
		log.Panicf("db init error: %v", err)
	}
	return storage
}
