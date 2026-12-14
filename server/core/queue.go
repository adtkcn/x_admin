package core

import (
	"log"

	"x_admin/core/ordered_queue"
	"x_admin/core/queue"
	"x_admin/core/queue_delay"
)

// Queue 基础全局队列实例，使用队列专用 Redis 连接池，避免长连接 BLPOP 挤占业务请求连接。
// 业务层（如 app/task）直接复用，无需自行构造 Queue。
var Queue = func() queue.Queue {
	q, err := queue.NewRedisQueue(QueueRedis, "queue:")

	if err != nil {
		log.Fatalf("init default queue error: %v", err)
	}
	return q
}()

// QueueDelay 全局延迟投递队列实例，与 Queue 独立，基于 Redis ZSET 到期轮询。
// 业务层用于定时/延迟消息（如订单超时关闭、延时通知）。
var QueueDelay = func() queue_delay.DelayedQueue {
	q, err := queue_delay.NewRedisDelayedQueue(QueueRedis, "queue_delay:")

	if err != nil {
		log.Fatalf("init default queue_delay error: %v", err)
	}
	return q
}()

// OrderedQueue 全局有序队列：按分片键（如 deviceId）哈希到 N 个分片，每片全局只有一个消费者，
// 同键消息严格有序、跨键并行。消费者靠 Redis 租约认领分片，多实例自动分摊、
// 实例崩溃由 TTL 到期后其他实例接管，部署侧无需任何配置。
//
// 与 Queue 的分工：Queue 是竞争消费（只看吞吐、不管顺序），OrderedQueue 是分片消费（同键有序）。
// 设备报文处理走本队列，其余异步任务仍走 Queue。
var OrderedQueue = func() ordered_queue.OrderedQueue {
	q, err := ordered_queue.NewRedisOrderedQueue(QueueRedis, "oqueue:", 16)
	if err != nil {
		log.Fatalf("init ordered queue error: %v", err)
	}
	return q
}()
