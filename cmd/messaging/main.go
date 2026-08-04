package main

import (
	"context"
	"fmt"
	"log"
	"os"

	kafkautils "github.com/JonathanCBU/citi_bike_cli/internal/kafka_utils"
	"github.com/joho/godotenv"
	"github.com/segmentio/kafka-go"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	kafkaAddr := os.Getenv("KAFKA_ADDR")
	manager, err := kafkautils.NewKafakManager(kafkaAddr)
	if err != nil {
		log.Fatal("Error creating kafka manager")
	}
	defer manager.Close()

	err = manager.Init()
	if err != nil {
		log.Fatal("Failed to init kafka manager")
	}

	t, err := manager.Topics()
	if err != nil {
		log.Fatal("Failed to inspect topics")
	}

	for _, topic := range t {
		fmt.Println(topic)
	}

	w := &kafka.Writer{
		Addr:     kafka.TCP("localhost:9092", "localhost:9093", "localhost:9094"),
		Balancer: &kafka.LeastBytes{},
	}

	err = w.WriteMessages(context.Background(),
		kafka.Message{
			Topic: "change",
			Key:   []byte("change"),
			Value: []byte("Hello World!"),
		},
	)
	if err != nil {
		log.Fatal("failed to write messages:", err)
	}

	if err := w.Close(); err != nil {
		log.Fatal("failed to close writer:", err)
	}
}
