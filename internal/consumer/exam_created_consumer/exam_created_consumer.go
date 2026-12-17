package examcreatedconsumer

import "context"

type handler interface {
	SaveExamRef(ctx context.Context, examID int64, title string, teacherID int64) error
}

type ExamCreatedConsumer struct {
	handler     handler
	kafkaBroker []string
	topicName   string
}

func NewExamCreatedConsumer(handler handler, kafkaBroker []string, topicName string) *ExamCreatedConsumer {
	return &ExamCreatedConsumer{handler: handler, kafkaBroker: kafkaBroker, topicName: topicName}
}
