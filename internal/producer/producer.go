package producer

import (
	"context"
	"encoding/json"
	"log"

	"github.com/segmentio/kafka-go"
)

type Producer struct {
	writer *kafka.Writer
}

func New(brokers []string) *Producer {
	return &Producer{
		writer: &kafka.Writer{
			Addr:                   kafka.TCP(brokers...),
			AllowAutoTopicCreation: true,
			Balancer:               &kafka.LeastBytes{},
		},
	}
}

func (p *Producer) Publish(ctx context.Context, topic string, value any) {
	if p == nil || p.writer == nil {
		return
	}
	body, err := json.Marshal(value)
	if err != nil {
		log.Println(err)
		return
	}
	if err := p.writer.WriteMessages(ctx, kafka.Message{Topic: topic, Value: body}); err != nil {
		log.Println(err)
	}
}
