package resultcalculatedconsumer

import (
	"context"
	"encoding/json"
	"log"

	"github.com/segmentio/kafka-go"

	"github.com/Shakirullah01/OnlineExam/internal/models"
)

func (c *ResultCalculatedConsumer) Consume(ctx context.Context) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: c.kafkaBroker, GroupID: "exam-result-calculated", Topic: c.topicName, StartOffset: kafka.FirstOffset,
	})
	defer r.Close()

	for {
		msg, err := r.ReadMessage(ctx)
		if err != nil {
			log.Println(err)
			return
		}
		var e models.ResultCalculatedEvent
		if err := json.Unmarshal(msg.Value, &e); err != nil {
			continue
		}
		_ = c.handler.MarkGraded(ctx, e.AttemptID)
	}
}
