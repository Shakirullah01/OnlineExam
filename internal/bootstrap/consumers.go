package bootstrap

import (
	"github.com/Shakirullah01/OnlineExam/config"
	examcreatedconsumer "github.com/Shakirullah01/OnlineExam/internal/consumer/exam_created_consumer"
	examsubmittedconsumer "github.com/Shakirullah01/OnlineExam/internal/consumer/exam_submitted_consumer"
	resultcalculatedconsumer "github.com/Shakirullah01/OnlineExam/internal/consumer/result_calculated_consumer"
	"github.com/Shakirullah01/OnlineExam/internal/services/examService"
	"github.com/Shakirullah01/OnlineExam/internal/services/resultService"
)

func InitExamCreatedConsumer(cfg *config.Config, svc *resultService.ResultService) *examcreatedconsumer.ExamCreatedConsumer {
	return examcreatedconsumer.NewExamCreatedConsumer(svc, cfg.Kafka.Brokers(), cfg.Kafka.ExamCreatedTopic)
}

func InitExamSubmittedConsumer(cfg *config.Config, svc *resultService.ResultService) *examsubmittedconsumer.ExamSubmittedConsumer {
	return examsubmittedconsumer.NewExamSubmittedConsumer(svc, cfg.Kafka.Brokers(), cfg.Kafka.ExamSubmittedTopic)
}

func InitResultCalculatedConsumer(cfg *config.Config, svc *examService.ExamService) *resultcalculatedconsumer.ResultCalculatedConsumer {
	return resultcalculatedconsumer.NewResultCalculatedConsumer(svc, cfg.Kafka.Brokers(), cfg.Kafka.ResultCalculatedTopic)
}
