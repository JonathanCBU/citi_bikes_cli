package kafkautils

import (
	"context"
	"encoding/json"

	"github.com/segmentio/kafka-go"
)

type KafkaConsumer[T ICustomTopic] struct {
	reader *kafka.Reader
	Topic  TopicName
}

func NewKafkaConsumer[T ICustomTopic](addrs []string, topic TopicName) (*KafkaConsumer[T], error) {
	config := &kafka.ReaderConfig{
		Brokers: addrs,
		Topic:   topic.ToString(),
	}

	reader := kafka.NewReader(*config)

	if err := reader.SetOffset(kafka.LastOffset); err != nil {
		reader.Close()
		return nil, err
	}

	return &KafkaConsumer[T]{
		reader: reader,
		Topic:  topic,
	}, nil
}

func (r *KafkaConsumer[T]) Close() error {
	return r.reader.Close()
}

func (r *KafkaConsumer[T]) SetOffset(offset int64) error {
	return r.reader.SetOffset(offset)
}

func (r *KafkaConsumer[T]) ReadMessage(ctx context.Context) (kafka.Message, error) {
	return r.reader.ReadMessage(ctx)
}

func (r *KafkaConsumer[T]) ParseMessage(msg kafka.Message) (*T, error) {
	t := new(T)
	if err := json.Unmarshal(msg.Value, t); err != nil {
		return nil, err
	}
	return t, nil
}
