package kafkautils

import "github.com/segmentio/kafka-go"

type KafkaManager struct {
	conn *kafka.Conn
}

func NewKafakManager(addr string) (*KafkaManager, error) {
	conn, err := kafka.Dial("tcp", addr)
	if err != nil {
		return nil, err
	}
	return &KafkaManager{conn: conn}, nil
}

func (m *KafkaManager) Close() error {
	return m.conn.Close()
}

func (m *KafkaManager) Init() error {
	topics := GetTopicDefinitions()
	return m.conn.CreateTopics(topics...)
}

func (m *KafkaManager) Topics() ([]string, error) {
	partitions, err := m.conn.ReadPartitions()
	if err != nil {
		return nil, err
	}

	ts := make([]string, len(partitions))
	for i, p := range partitions {
		ts[i] = p.Topic
	}
	return ts, nil
}
