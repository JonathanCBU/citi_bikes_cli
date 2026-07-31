package cache

import (
	"context"
	"log"
	"os"

	"github.com/JonathanCBU/citi_bike_cli/internal/poll"
	"github.com/redis/go-redis/v9"

	"github.com/joho/godotenv"
)

func Startup() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	cacheAddr := os.Getenv("CACHE_ADDR")
	if cacheAddr == "" {
		log.Fatal("Could not find cache address")
	}
	rdb := redis.NewClient(&redis.Options{
		Addr:     cacheAddr,
		Password: "",
		DB:       0,
		Protocol: 2,
	})

	ctx := context.Background()

	pollWorker, err := poll.NewPollWorker(ctx, rdb)

	// TODO: read and cache station info

	defer rdb.Close()
}
