package core

import (
	"log"
	"time"
	"x_admin/config"

	"github.com/redis/go-redis/v9"
)

var (
	// Redis 业务请求/Cron/缓存等普通命令共用的客户端。
	Redis = newRedisClient()

	// QueueRedis 队列消费者专用客户端：BLPOP、分片租约续租等长连接命令只占这个池，
	// 避免阻塞消费者把 Redis 连接池占满，导致普通命令排队等待连接。
	QueueRedis = newRedisClient()
)

// newRedisClient 按配置创建一个 Redis 客户端。两个客户端配置一致、连接池各自独立。
func newRedisClient() *redis.Client {
	opt, err := redis.ParseURL(config.RedisConfig.Url)
	if err != nil {
		log.Fatal("解析redis url失败: ", err)
	}
	// 启用 RESP3 协议：pubsub 走独立 push 通道，不再挤占普通命令回复
	opt.Protocol = 3
	if config.RedisConfig.PoolSize > 0 {
		opt.PoolSize = config.RedisConfig.PoolSize
	}
	opt.MaxIdleConns = config.RedisConfig.MaxIdleConns
	opt.ConnMaxLifetime = time.Duration(config.RedisConfig.ConnMaxLifetime) * time.Second

	return redis.NewClient(opt)
}
