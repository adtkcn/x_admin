package ordered_queue

import (
	"x_admin/config"

	"github.com/redis/go-redis/v9"
)

// DefaultShards 默认分片数 = 全局最大并行度。
// 投产后可以改，但改 N 会让同一设备的存量消息与新消息落到不同分片，顺序当场断裂；
// 必须换队列名（或等旧分片排空）后再改。故只做构造期参数，不做运行时热调。
const DefaultShards = 16

// NewRedisOrderedQueue 创建一个新的 Redis 有序队列
func NewRedisOrderedQueue(redisClient *redis.Client, prefix string, shards int) (OrderedQueue, error) {
	if shards == 0 {
		shards = DefaultShards
	}
	return newRedisBackend(redisClient, config.RedisConfig.RedisPrefix+prefix, shards), nil
}
