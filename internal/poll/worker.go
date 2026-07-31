package poll

import (
	"context"

	"github.com/JonathanCBU/citi_bike_cli/internal/cli/stations"
	"github.com/redis/go-redis/v9"
)

type PollWorker struct {
	ctx    context.Context
	client *redis.Client
}

func NewPollWorker(ctx context.Context, client *redis.Client) (*PollWorker, error) {
	return &PollWorker{
		ctx:    ctx,
		client: client,
	}, nil
}

func (p *PollWorker) Refresh() error {
	details, headline, err := stations.DistillDetails(nil)
	if err != nil {
		return err
	}

	p.client.JSONSet(p.ctx, "details", "$", details)
	p.client.JSONSet(p.ctx, "headline", "$", headline)

	return nil
}
