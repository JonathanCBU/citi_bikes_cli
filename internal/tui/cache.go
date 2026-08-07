package tui

import (
	"context"
	"log"

	"github.com/JonathanCBU/citi_bike_cli/internal/cache"
	"github.com/JonathanCBU/citi_bike_cli/internal/station"
)

type cacheContents struct {
	bikeStations *station.DetailsMap
}

func getJSON[S any](ctx context.Context, cc *cache.CacheClient, key string) (*S, error) {
	var contents *S
	if err := cc.GetJSON(ctx, key, &contents); err != nil {
		return nil, err
	}
	return contents, nil
}

func loadCache(ctx context.Context, cc *cache.CacheClient) (*cacheContents, error) {
	log.Println("Loading from cache!")
	bikeStations, err := getJSON[station.DetailsMap](ctx, cc, "station-details")
	if err != nil {
		return nil, err
	}
	return &cacheContents{
		bikeStations: bikeStations,
	}, nil
}
