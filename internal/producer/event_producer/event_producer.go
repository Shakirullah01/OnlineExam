package eventproducer

import (
	"fmt"

	"github.com/segmentio/kafka-go"
)

type EventProducer struct {
	writer *kafka.Writer
}

func NewEventProducer(host string, port int) *EventProducer {
	return &EventProducer{writer: &kafka.Writer{
		Addr:                   kafka.TCP(fmt.Sprintf("%s:%d", host, port)),
		AllowAutoTopicCreation: true,
		Balancer:               &kafka.LeastBytes{},
	}}
}
