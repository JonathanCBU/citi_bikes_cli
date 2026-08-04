package kafkautils

import (
	"context"

	"github.com/segmentio/kafka-go"
)

type KafkaProducer[T ICustomTopic] struct {
	writer *kafka.Writer
	Topic  TopicName
}

func NewKafkaProducer[T ICustomTopic](addr string, topic TopicName) (*KafkaProducer[T], error) {
	w := &kafka.Writer{
		Addr:  kafka.TCP(addr),
		Topic: topic.ToString(),
	}

	return &KafkaProducer[T]{
		writer: w,
		Topic:  topic,
	}, nil
}

func (w *KafkaProducer[T]) Close() error {
	return w.writer.Close()
}

func (w *KafkaProducer[T]) WriteBatch(ctx context.Context, batch []T) error {
	topics := make([]kafka.Message, len(batch))
	for i, t := range batch {
		if msg, err := t.Prepare(); err == nil {
			topics[i] = *msg
		} else {
			return err
		}
	}
	return w.writer.WriteMessages(ctx, topics...)
}
