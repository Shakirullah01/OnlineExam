package bootstrap

import (
	"context"
	"log"

	"github.com/Shakirullah01/OnlineExam/config"
	"github.com/Shakirullah01/OnlineExam/internal/storage/examstorage"
)

func InitExamStorage(cfg *config.Config) *examstorage.Storage {
	storage, err := examstorage.New(context.Background(), cfg.Database.DSN())
	if err != nil {
		log.Panicf("db init error: %v", err)
	}
	return storage
}
