package core_goredis_pool

import (
	"context"
	"fmt"
	"time"

	core_redis_pool "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/repository/redis/pool"
	"github.com/redis/go-redis/v9"
)

type Pool struct {
	*redis.Client
	ttl time.Duration
}

func NewPool(ctx context.Context, cfg Config) (*Pool, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping: %w", err)
	}

	return &Pool{
		Client: client,
		ttl:    cfg.TTL,
	}, nil
}

func (p *Pool) Get(
	ctx context.Context,
	key string,
) core_redis_pool.StringCmd {
	cmd := p.Client.Get(ctx, key)
	return &goredisStringCmd{cmd}
}

func (p *Pool) Set(
	ctx context.Context,
	key string,
	value any,
	ttl time.Duration,
) core_redis_pool.StatusCmd {
	cmd := p.Client.Set(ctx, key, value, ttl)
	return &goredisStatusCmd{cmd}
}

func (p *Pool) Del(
	ctx context.Context,
	keys ...string,
) core_redis_pool.IntCmd {
	cmd := p.Client.Del(ctx, keys...)
	return &goredisIntCmd{cmd}
}

func (p *Pool) HGet(
	ctx context.Context,
	key,
	field string,
) core_redis_pool.StringCmd {
	cmd := p.Client.HGet(ctx, key, field)
	return &goredisStringCmd{cmd}
}

func (p *Pool) HSet(
	ctx context.Context,
	key string,
	values ...any,
) core_redis_pool.IntCmd {
	cmd := p.Client.HSet(ctx, key, values...)
	return &goredisIntCmd{cmd}
}

func (p *Pool) TTL() time.Duration {
	return p.ttl
}
