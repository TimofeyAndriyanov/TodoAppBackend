package core_redis_pool

import (
	"errors"

	"github.com/redis/go-redis/v9"
)

var NotFound = errors.New("not found")

func mapError(err error) error {
	if errors.Is(err, redis.Nil) {
		return NotFound
	}
	return err
}
