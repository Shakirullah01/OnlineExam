package bootstrap

import (
	"github.com/Shakirullah01/OnlineExam/config"
	eventproducer "github.com/Shakirullah01/OnlineExam/internal/producer/event_producer"
)

func InitEventProducer(cfg *config.Config) *eventproducer.EventProducer {
	return eventproducer.NewEventProducer(cfg.Kafka.Host, cfg.Kafka.Port)
}
