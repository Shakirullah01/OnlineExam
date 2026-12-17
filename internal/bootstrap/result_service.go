package bootstrap

import (
	"github.com/Shakirullah01/OnlineExam/config"
	eventproducer "github.com/Shakirullah01/OnlineExam/internal/producer/event_producer"
	"github.com/Shakirullah01/OnlineExam/internal/services/resultService"
	"github.com/Shakirullah01/OnlineExam/internal/storage/cache"
	"github.com/Shakirullah01/OnlineExam/internal/storage/resultstorage"
)

func InitResultService(storage *resultstorage.Storage, cache *cache.Cache, events *eventproducer.EventProducer, cfg *config.Config) *resultService.ResultService {
	return resultService.NewResultService(storage, cache, events, cfg.Kafka.ResultCalculatedTopic)
}
