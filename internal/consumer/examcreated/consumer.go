package examcreated

import (
	"context"
	"encoding/json"
	"log"

	"github.com/segmentio/kafka-go"
)

type handler interface {
	SaveExamRef(ctx context.Context, examID int64, title string, teacherID int64) error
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
		GroupID:     "result-" + c.topic,
		Topic:       c.topic,
		StartOffset: kafka.FirstOffset,
		MaxBytes:    1e6,
	})
	defer reader.Close()

	for {
		msg, err := reader.ReadMessage(ctx)
		if err != nil {
			log.Println(c.topic, err)
			return
		}
		var body struct {
			ExamID    int64  `json:"exam_id"`
			Title     string `json:"title"`
			TeacherID int64  `json:"teacher_id"`
		}
		if err := json.Unmarshal(msg.Value, &body); err != nil || body.ExamID <= 0 || body.Title == "" || body.TeacherID <= 0 {
			log.Println("bad exam.created message")
			continue
		}
		if err := c.handler.SaveExamRef(context.Background(), body.ExamID, body.Title, body.TeacherID); err != nil {
			log.Println(err)
		}
	}
}
