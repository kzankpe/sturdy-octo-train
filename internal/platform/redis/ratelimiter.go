package redis

import (
	"context"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

type RateLimiter struct {
	client *goredis.Client
	limit  int
	window time.Duration
}

func NewRateLimiter(
	client *goredis.Client,
	limit int,
	window time.Duration,
) *RateLimiter {
	return &RateLimiter{
		client: client,
		limit:  limit,
		window: window,
	}
}

func (r *RateLimiter) Allow(
	ctx context.Context,
	key string,
) (bool, error) {
	redisKey := fmt.Sprintf("rate-limit:%s", key)

	count, err := r.client.Incr(ctx, redisKey).Result()
	if err != nil {
		return false, err
	}

	if count == 1 {
		if err := r.client.Expire(
			ctx,
			redisKey,
			r.window,
		).Err(); err != nil {
			return false, err
		}
	}

	return count <= int64(r.limit), nil
}
