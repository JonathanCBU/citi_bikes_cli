package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/JonathanCBU/citi_bike_cli/internal/api"
	"github.com/JonathanCBU/citi_bike_cli/internal/cache"
	ku "github.com/JonathanCBU/citi_bike_cli/internal/kafka_utils"
	"github.com/JonathanCBU/citi_bike_cli/internal/poller"
	"github.com/JonathanCBU/citi_bike_cli/internal/station"
	"github.com/joho/godotenv"
)

const (
	pollInterval time.Duration = 3 * time.Minute
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	cc, err := cache.NewCacheClient(os.Getenv("CACHE_ADDR"))
	if err != nil {
		log.Fatal(err)
	}
	defer cc.Close()

	rawStatus, err := api.ReadStationStatus()
	if err != nil {
		panic("Failed to read status")
	}

	rawInfo, err := api.ReadStationInfo()
	if err != nil {
		panic("Failed to read info")
	}

	changeProducer, err := ku.NewKafkaProducer[*ku.ChangeTopic](os.Getenv("KAFKA_ADDR"), ku.ChangeTopicName)
	if err != nil {
		log.Fatal("Failed to initiate change producer")
	}

	manager := station.NewStationManager(*rawInfo, *rawStatus, true, nil)
	poller := poller.NewPoller(cc, manager, changeProducer)

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	if err := poller.Run(ctx, pollInterval); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}
