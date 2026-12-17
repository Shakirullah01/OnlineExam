package examsubmitted

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

type handler interface {
	SaveSubmission(ctx context.Context, attemptID, examID, studentID int64, submittedAt time.Time) error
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
			AttemptID   int64     `json:"attempt_id"`
			ExamID      int64     `json:"exam_id"`
			StudentID   int64     `json:"student_id"`
			SubmittedAt time.Time `json:"submitted_at"`
		}
		if err := json.Unmarshal(msg.Value, &body); err != nil || body.AttemptID <= 0 || body.ExamID <= 0 || body.StudentID <= 0 || body.SubmittedAt.IsZero() {
			log.Println("bad exam.submitted message")
			continue
		}
		if err := c.handler.SaveSubmission(context.Background(), body.AttemptID, body.ExamID, body.StudentID, body.SubmittedAt); err != nil {
			log.Println(err)
		}
	}
}
