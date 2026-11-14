package queue_delay

import (
	"x_admin/config"

	"github.com/redis/go-redis/v9"
)

// var prefix = config.RedisConfig.RedisPrefix + "queue_delay:"

func NewRedisDelayedQueue(redisClient *redis.Client, prefix string) (DelayedQueue, error) {
	prefix = config.RedisConfig.RedisPrefix + prefix
	return newRedisDelayedBackend(redisClient, prefix), nil
}
