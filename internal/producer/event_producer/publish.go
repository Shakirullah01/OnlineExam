package eventproducer

import (
	"context"
	"encoding/json"
	"log"

	"github.com/segmentio/kafka-go"
)

func (p *EventProducer) Publish(ctx context.Context, topic string, value any) {
	body, err := json.Marshal(value)
	if err != nil {
		log.Println(err)
		return
	}
	if err := p.writer.WriteMessages(ctx, kafka.Message{Topic: topic, Value: body}); err != nil {
		log.Println(err)
	}
}
