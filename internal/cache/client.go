package cache

import (
	"context"
	"encoding/json"

	"github.com/redis/go-redis/v9"
)

type CacheClient struct {
	client *redis.Client
}

func NewCacheClient(addr string) (*CacheClient, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: "",
		DB:       0,
		Protocol: 2,
	})
	return &CacheClient{
		client: rdb,
	}, nil
}

func (c *CacheClient) Close() error {
	return c.client.Close()
}

func (c *CacheClient) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

func (c *CacheClient) SetString(ctx context.Context, key string, value string) error {
	return c.client.Set(ctx, key, value, 0).Err()
}

func (c *CacheClient) SetJSON(ctx context.Context, key string, value any) error {
	b, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, b, 0).Err()
}

func (c *CacheClient) GetJSON(ctx context.Context, key string, dest any) error {
	b, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		return err
	}
	return json.Unmarshal(b, dest)
}
