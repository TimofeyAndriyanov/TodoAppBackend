package core_goredis_pool

import "github.com/redis/go-redis/v9"

type goredisStringCmd struct {
	*redis.StringCmd
}

type goredisIntCmd struct {
	*redis.IntCmd
}

type goredisStatusCmd struct {
	*redis.StatusCmd
}
