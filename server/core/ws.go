package core

import (
	"log"

	"x_admin/config"
	"x_admin/core/pubsub"
	"x_admin/core/ws"
)

// Ws WebSocket 管理器,作为基础设施方便全局使用
var Ws = ws.NewManager()

func init() {
	// 事件总线：集群用 Redis Pub/Sub 跨实例广播，单机用进程内 local 后端（不依赖 Redis）。
	// 房间管理两种模式均由 ws 本地内存维护。
	var em pubsub.Emitter
	var err error
	rdb := Redis // 在线计数客户端；单机模式置 nil

	if config.AppConfig.ClusterMode {
		em, err = pubsub.NewRedisPubSub(Redis, "ws:")
	} else {
		em, err = pubsub.NewLocalPubSub()
		rdb = nil // 单机模式不使用 Redis 在线计数
	}
	if err != nil {
		log.Fatalf("[ws] init pubsub error: %v", err)
	}

	Ws.Init(em, rdb, "ws:")
	go Ws.Start()
}
