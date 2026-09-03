package redis

import (
	"context"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"github.com/kzankpe/sturdy-octo-train/internal/platform/config"
)

type Client struct {
	Client *goredis.Client
}

func New(
	ctx context.Context,
	cfg config.RedisConfig,
) (*Client, error) {
	options, err := goredis.ParseURL(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf(
			"parse redis config: %w",
			err,
		)
	}

	client := goredis.NewClient(options)

	pingCtx, cancel := context.WithTimeout(
		ctx,
		2*time.Second,
	)
	defer cancel()

	if err := client.Ping(pingCtx).Err(); err != nil {
		_ = client.Close()

		return nil, fmt.Errorf(
			"ping redis: %w",
			err,
		)
	}

	return &Client{
		Client: client,
	}, nil
}

func (r *Client) Close() error {
	return r.Client.Close()
}

func (r *Client) HealthCheck(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(
		ctx,
		2*time.Second,
	)
	defer cancel()

	return r.Client.Ping(ctx).Err()
}
