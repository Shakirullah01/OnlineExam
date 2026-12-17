package resultcalculated

import (
	"context"
	"encoding/json"
	"log"

	"github.com/segmentio/kafka-go"
)

type handler interface {
	MarkGraded(ctx context.Context, attemptID int64) error
}

type Consumer struct {
	handler handler
	brokers []string
	topic   string
}

func New(handler handler, brokers []string, topic string) *Consumer {
	return &Consumer{handler: handler, brokers: brokers, topic: topic}
}

func (c *Consumer) Consume(ctx context.Context) {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     c.brokers,
		GroupID:     "exam-service",
		Topic:       c.topic,
		StartOffset: kafka.FirstOffset,
		MaxBytes:    1e6,
	})
	defer reader.Close()

	for {
		msg, err := reader.ReadMessage(ctx)
		if err != nil {
			log.Println(err)
			return
		}
		var body struct {
			AttemptID int64 `json:"attempt_id"`
		}
		if err := json.Unmarshal(msg.Value, &body); err != nil || body.AttemptID <= 0 {
			log.Println("bad result.calculated message")
			continue
		}
		if err := c.handler.MarkGraded(ctx, body.AttemptID); err != nil {
			log.Println(err)
		}
	}
}
