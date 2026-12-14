package pubsub

import (
	"x_admin/config"

	"github.com/redis/go-redis/v9"
)

func NewPubSub(redisClient *redis.Client, prefix string) (Emitter, error) {
	if config.AppConfig.ClusterMode == true {
		return NewRedisPubSub(redisClient, prefix)
	}
	return NewLocalPubSub()
}

func NewRedisPubSub(redisClient *redis.Client, prefix string) (Emitter, error) {
	prefix = config.RedisConfig.RedisPrefix + prefix
	return newRedisEmitter(redisClient, prefix), nil
}

// NewLocalPubSub 创建本地（进程内）Emitter，事件仅在当前进程内分发。
// 不依赖任何外部组件，常用于单实例部署或单元测试。
func NewLocalPubSub() (Emitter, error) {
	return &localEmitter{reg: newRegistry()}, nil
}
