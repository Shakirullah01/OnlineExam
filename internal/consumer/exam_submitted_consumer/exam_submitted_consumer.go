package examsubmittedconsumer

import (
	"context"
	"time"
)

type handler interface {
	SaveSubmission(ctx context.Context, attemptID, examID, studentID int64, at time.Time) error
}

type ExamSubmittedConsumer struct {
	handler     handler
	kafkaBroker []string
	topicName   string
}

func NewExamSubmittedConsumer(handler handler, kafkaBroker []string, topicName string) *ExamSubmittedConsumer {
	return &ExamSubmittedConsumer{handler: handler, kafkaBroker: kafkaBroker, topicName: topicName}
}
