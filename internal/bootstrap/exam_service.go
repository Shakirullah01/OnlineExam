package bootstrap

import (
	"github.com/Shakirullah01/OnlineExam/config"
	"github.com/Shakirullah01/OnlineExam/internal/pb/result_api"
	eventproducer "github.com/Shakirullah01/OnlineExam/internal/producer/event_producer"
	"github.com/Shakirullah01/OnlineExam/internal/services/examService"
	"github.com/Shakirullah01/OnlineExam/internal/storage/cache"
	"github.com/Shakirullah01/OnlineExam/internal/storage/examstorage"
)

func InitExamService(storage *examstorage.Storage, cache *cache.Cache, events *eventproducer.EventProducer, grader result_api.ResultClient, cfg *config.Config) *examService.ExamService {
	return examService.NewExamService(storage, cache, events, grader, cfg.Kafka.ExamCreatedTopic, cfg.Kafka.ExamSubmittedTopic)
}
