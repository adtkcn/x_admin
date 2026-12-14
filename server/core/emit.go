package core

import (
	"log"

	"x_admin/config"
	"x_admin/core/pubsub"
)

// Emit IoT 侧事件总线（跨实例广播）：目前用于「产品模型 / 规则链执行树」本地缓存失效。
//
// 与 Ws 使用独立频道前缀（{RedisPrefix}emit:），职责隔离、事件类型互不重叠。
// 消费方在 iot_service 包 init 中订阅；生产方在管理端 CRUD 后 Emit。
// 单机部署时也走 Redis 广播（多实例语义一致，代码分支不区分）。
var Emit pubsub.Emitter

func init() {
	em, err := pubsub.NewPubSub(Redis, config.RedisConfig.RedisPrefix+"emit:")

	if err != nil {
		log.Fatalf("[emit] init error: %v", err)
	}
	Emit = em
}
