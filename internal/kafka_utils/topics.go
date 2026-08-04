package kafkautils

import (
	"github.com/segmentio/kafka-go"
)

type TopicName string

func (t TopicName) ToString() string {
	return string(t)
}

type ICustomTopic interface {
	Prepare() (*kafka.Message, error)
}

func GetTopicDefinitions() []kafka.TopicConfig {
	return []kafka.TopicConfig{
		{
			Topic:             changeTopicName.ToString(),
			NumPartitions:     1,
			ReplicationFactor: 1,
		},
	}
}
