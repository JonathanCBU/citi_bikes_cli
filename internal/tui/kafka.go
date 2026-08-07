package tui

import (
	"context"
	"log"

	tea "charm.land/bubbletea/v2"
	ku "github.com/JonathanCBU/citi_bike_cli/internal/kafka_utils"
)

// StationsChangedMsg means a ChangeTopic event arrived. Its payload
// isn't used — per the thin-signal design, any message just means
// "go re-read the cache."
type StationsChangedMsg struct{}

// kafkaErrMsg surfaces a broken consumer instead of failing silently.
type kafkaErrMsg struct{ err error }

// listenForChanges blocks on the next Kafka message and returns exactly
// one tea.Msg. It does NOT loop — Bubble Tea commands run once and
// return. Re-arming happens by calling this again from Update after
// every message, success or failure, so the listener never goes quiet.
func listenForChanges(consumer *ku.KafkaConsumer[*ku.ChangeTopic]) tea.Cmd {
	return func() tea.Msg {
		msg, err := consumer.ReadMessage(context.Background())
		if err != nil {
			return kafkaErrMsg{err: err}
		}
		event, err := consumer.ParseMessage(msg)
		if err != nil {
			return kafkaErrMsg{err: err}
		}
		log.Printf("change event: offset=%d reason=%s stations=%d",
			msg.Offset, (*event).Reason, len((*event).BikeStations))
		return StationsChangedMsg{}
	}
}
