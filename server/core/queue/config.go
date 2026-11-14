package queue

import (
	"x_admin/config"

	"github.com/redis/go-redis/v9"
)

func NewRedisQueue(redisClient *redis.Client, prefix string) (Queue, error) {

	prefix = config.RedisConfig.RedisPrefix + prefix

	return newRedisBackend(redisClient, prefix), nil
}
