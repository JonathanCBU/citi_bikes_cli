package main

import (
	"log"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/JonathanCBU/citi_bike_cli/internal/cache"
	ku "github.com/JonathanCBU/citi_bike_cli/internal/kafka_utils"
	"github.com/JonathanCBU/citi_bike_cli/internal/tui"
)

func main() {
	cc, err := cache.NewCacheClient(os.Getenv("CACHE_ADDR"))
	if err != nil {
		log.Fatal(err)
	}
	defer cc.Close()

	changeConsumer, err := ku.NewKafkaConsumer[*ku.ChangeTopic](
		[]string{os.Getenv("KAFKA_ADDR")},
		ku.ChangeTopicName,
	)
	if err != nil {
		log.Fatal(err)
	}
	defer changeConsumer.Close()

	app, err := tui.NewApp(cc, changeConsumer)
	if err != nil {
		log.Fatal("Failed to initialize app")
	}

	if _, err := tea.NewProgram(app).Run(); err != nil {
		log.Fatal("Error running program:", err)
		os.Exit(1)
	}
}
