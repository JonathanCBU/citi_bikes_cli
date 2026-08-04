package kafkautils

import (
	"encoding/json"
	"time"

	"github.com/segmentio/kafka-go"
)

const changeTopicName CustomTopicType = "change"

type ChangeTopic struct {
	Timestamp    time.Time `json:"timestamp"`
	BikeStations []string  `json:"bike_stations"`
	PollCycle    int64     `json:"poll_cycle"`
	Reason       string    `json:"reason"`
	Key          *string   `json:"-"`
}

func (t *ChangeTopic) Prepare() (*kafka.Message, error) {
	v, err := json.Marshal(t)
	if err != nil {
		return nil, err
	}

	var key []byte
	if t.Key != nil {
		key = []byte(*t.Key)
	}

	return &kafka.Message{
		Topic: string(changeTopicName),
		Key:   key,
		Value: v,
	}, nil
}

var _ ICustomTopic = (*ChangeTopic)(nil)
