package core_goredis_pool

import (
	"errors"

	core_redis_pool "github.com/minorytanaka/todoapp-golang/internal/core/repository/redis/pool"
	"github.com/redis/go-redis/v9"
)

type goredisStringCmd struct {
	cmd *redis.StringCmd
}

func (c goredisStringCmd) Bytes() ([]byte, error) {
	bytes, err := c.cmd.Bytes()
	if err != nil {
		return nil, mapErrors(err)
	}

	return bytes, nil
}

type goredisStatusCmd struct {
	cmd *redis.StatusCmd
}

func (c goredisStatusCmd) Err() error {
	return mapErrors(c.cmd.Err())
}

type goredisIntCmd struct {
	cmd *redis.IntCmd
}

func (c goredisIntCmd) Err() error {
	return mapErrors(c.cmd.Err())
}

type goredisBoolCmd struct {
	cmd *redis.BoolCmd
}

func (c goredisBoolCmd) Err() error {
	return mapErrors(c.cmd.Err())
}

func mapErrors(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, redis.Nil) {
		return core_redis_pool.ErrNotFound
	}

	return err
}
