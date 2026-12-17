package resultcalculatedconsumer

import "context"

type handler interface {
	MarkGraded(ctx context.Context, attemptID int64) error
}

type ResultCalculatedConsumer struct {
	handler     handler
	kafkaBroker []string
	topicName   string
}

func NewResultCalculatedConsumer(handler handler, kafkaBroker []string, topicName string) *ResultCalculatedConsumer {
	return &ResultCalculatedConsumer{handler: handler, kafkaBroker: kafkaBroker, topicName: topicName}
}
