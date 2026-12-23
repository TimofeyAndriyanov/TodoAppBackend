package core_goredis_pool

import (
	"errors"

	core_redis_pool "github.com/TimofeyAndriyanov/TodoAppBackend/internal/core/repository/redis/pool"
	"github.com/redis/go-redis/v9"
)

type goredisStringCmd struct {
	*redis.StringCmd
}

type goredisIntCmd struct {
	*redis.IntCmd
}

type goredisStatusCmd struct {
	*redis.StatusCmd
}

func (cmd *goredisStringCmd) Bytes() ([]byte, error) {
	bytes, err := cmd.StringCmd.Bytes()
	if err != nil {
		return []byte{}, mapError(err)
	}

	return bytes, err
}

func mapError(err error) error {
	if errors.Is(err, redis.Nil) {
		return core_redis_pool.NotFound
	}
	return err
}
