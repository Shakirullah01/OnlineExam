package examcreatedconsumer

import (
	"context"
	"encoding/json"
	"log"

	"github.com/segmentio/kafka-go"

	"github.com/Shakirullah01/OnlineExam/internal/models"
)

func (c *ExamCreatedConsumer) Consume(ctx context.Context) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: c.kafkaBroker, GroupID: "result-exam-created", Topic: c.topicName, StartOffset: kafka.FirstOffset,
	})
	defer r.Close()

	for {
		msg, err := r.ReadMessage(ctx)
		if err != nil {
			log.Println(err)
			return
		}
		var e models.ExamCreatedEvent
		if err := json.Unmarshal(msg.Value, &e); err != nil {
			continue
		}
		_ = c.handler.SaveExamRef(context.Background(), e.ExamID, e.Title, e.TeacherID)
	}
}
