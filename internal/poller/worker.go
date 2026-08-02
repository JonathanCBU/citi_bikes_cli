package poller

import (
	"context"
	"log"
	"time"

	"github.com/JonathanCBU/citi_bike_cli/internal/api"
	"github.com/JonathanCBU/citi_bike_cli/internal/cache"
	"github.com/JonathanCBU/citi_bike_cli/internal/station"
)

type Poller struct {
	cache   *cache.CacheClient
	manager *station.StationManager
}

func NewPoller(cache *cache.CacheClient, manager *station.StationManager) *Poller {
	return &Poller{cache: cache, manager: manager}
}

func (p *Poller) tick(ctx context.Context) error {
	rawStatus, err := api.ReadStationStatus()
	if err != nil {
		return err
	}
	rawInfo, err := api.ReadStationInfo()
	if err != nil {
		return err
	}

	p.manager.Refresh(*rawStatus, *rawInfo)

	err = p.cache.SetJSON(ctx, "station-headline", p.manager.Headline)
	if err != nil {
		return err
	}

	err = p.cache.SetJSON(ctx, "station-details", p.manager.MapByName)
	if err != nil {
		return err
	}

	return nil
}

func (p *Poller) Run(ctx context.Context, interval time.Duration) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	if err := p.tick(ctx); err != nil {
		log.Printf("initial poll failed: %v", err)
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := p.tick(ctx); err != nil {
				log.Printf("poll failed: %v", err)
			}
		}
	}
}
