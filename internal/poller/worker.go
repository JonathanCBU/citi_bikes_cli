package poller

import (
	"context"
	"log"
	"time"

	"github.com/JonathanCBU/citi_bike_cli/internal/api"
	"github.com/JonathanCBU/citi_bike_cli/internal/cache"
	ku "github.com/JonathanCBU/citi_bike_cli/internal/kafka_utils"
	"github.com/JonathanCBU/citi_bike_cli/internal/station"
)

type Poller struct {
	cache          *cache.CacheClient
	manager        *station.StationManager
	changeProducer *ku.KafkaProducer[*ku.ChangeTopic]
	pollCycle      int64
}

func NewPoller(cache *cache.CacheClient, manager *station.StationManager, changerProducer *ku.KafkaProducer[*ku.ChangeTopic]) *Poller {
	return &Poller{
		cache:          cache,
		manager:        manager,
		pollCycle:      0,
		changeProducer: changerProducer,
	}
}

func (p *Poller) tick(ctx context.Context) error {
	before := p.manager.MapByName
	rawStatus, err := api.ReadStationStatus()
	if err != nil {
		return err
	}
	rawInfo, err := api.ReadStationInfo()
	if err != nil {
		return err
	}

	p.manager.Refresh(*rawStatus, *rawInfo)
	p.pollCycle++

	if err := p.cache.SetJSON(ctx, "station-headline", p.manager.Headline); err != nil {
		return err
	}
	if err := p.cache.SetJSON(ctx, "station-details", p.manager.MapByName); err != nil {
		return err
	}

	return p.publishIfChanged(ctx, before, p.manager.MapByName)
}

func (p *Poller) publishIfChanged(ctx context.Context, before, after station.DetailsMap) error {
	reason := "tick"
	if before == nil {
		reason = "first-tick"
	}

	var changed []string
	for name, curr := range after {
		prev, existed := before[name]
		if !existed || prev != curr {
			changed = append(changed, curr.Name)
		}
	}

	if len(changed) == 0 {
		return nil
	}

	event := &ku.ChangeTopic{
		Timestamp:    time.Now(),
		BikeStations: changed,
		PollCycle:    p.pollCycle,
		Reason:       reason,
	}

	return p.changeProducer.WriteBatch(ctx, []*ku.ChangeTopic{event})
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
