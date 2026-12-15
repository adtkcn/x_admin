package main

import (
	"context"
	"net/http"
	"time"

	"x_admin/app/service/iot_service/pipeline"
	"x_admin/core"
	"x_admin/util/file_util"
)

// serverClose 按「先停派发、再断连接」的依赖逆序分七步释放资源：
//
//	HTTP → 本地组件（WS / 事件总线 / 缓存）→ 队列 → 时序批写落库 → Redis → DB → 文件根。
//
// 进入本函数时根 ctx 已取消，队列 worker / ASR588 监听器 / cron 调度均已停止派发。
func serverClose(server *http.Server) {
	shutdownHTTP(server)   // 1. HTTP：停止接收新请求，等待在途请求完成
	closeLocalComponents() // 2. 本地组件：WS、IoT 事件总线、本地缓存清理协程
	closeQueues()          // 3. 队列：普通 / 延迟 / 有序队列及消费者专用 Redis
	pipeline.StopSink()    // 4. 落库：队列已停生产、数据库未关，同步排空批写缓冲
	closeRedis()           // 5. Redis：通用连接
	closeDatabase()        // 6. DB：数据库连接
	closeFileRoot()        // 7. 文件：安全文件根目录
}

// shutdownHTTP 停止接收新请求，等待在途请求完成（最多等待 30s）。
func shutdownHTTP(server *http.Server) {
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		core.Logger.Errorf("HTTP 服务优雅关闭失败（强制退出）: %v", err)
	} else {
		core.Logger.Infof("HTTP 服务已停止接收新请求，在途请求处理完毕")
	}
}

// closeLocalComponents 关闭本进程内的组件：WebSocket 管理器、IoT 事件总线、本地缓存清理协程。
func closeLocalComponents() {
	// 停心跳、删在线 SET、关 PubSub。
	if core.Ws != nil {
		core.Ws.Close()
	}

	// IoT 事件总线（本地缓存跨实例失效通道）：订阅循环退出后本实例不再接收失效广播；
	// 必须在 Redis 关闭前执行，避免 PubSub 内部依赖已断。
	if core.Emit != nil {
		if err := core.Emit.Close(); err != nil {
			core.Logger.Errorf("IoT 事件总线关闭失败: %v", err)
		}
	}

	// 停全局本地缓存的后台清理协程。
	core.StopLocalCache()
}

// closeQueues 关闭各队列并释放底层资源。
// 有序队列必须先于 pipeline.StopSink 关闭：它还在往批写缓冲里投数据。各分片消费者退出前
// 会主动释放租约，未取走的消息留在分片里由接管实例接着消费。
func closeQueues() {
	if core.Queue != nil {
		if err := core.Queue.Close(); err != nil {
			core.Logger.Errorf("队列关闭失败: %v", err)
		}
	}
	if core.QueueDelay != nil {
		if err := core.QueueDelay.Close(); err != nil {
			core.Logger.Errorf("延迟队列关闭失败: %v", err)
		}
	}
	if core.OrderedQueue != nil {
		if err := core.OrderedQueue.Close(); err != nil {
			core.Logger.Errorf("有序队列关闭失败: %v", err)
		}
	}
	// 队列消费者专用连接池最后关闭：普通命令仍走 core.Redis，互不影响。
	if core.QueueRedis != nil {
		if err := core.QueueRedis.Close(); err != nil {
			core.Logger.Errorf("队列 Redis 连接关闭失败: %v", err)
		}
	}
}

// closeRedis 关闭通用 Redis 连接。
func closeRedis() {
	if core.Redis != nil {
		if err := core.Redis.Close(); err != nil {
			core.Logger.Errorf("Redis 关闭失败: %v", err)
		}
	}
}

// closeDatabase 关闭数据库连接。
func closeDatabase() {
	if core.GetDB() != nil {
		if db, err := core.GetDB().DB(); err == nil {
			if closeErr := db.Close(); closeErr != nil {
				core.Logger.Errorf("数据库连接关闭失败: %v", closeErr)
			}
		}
	}
}

// closeFileRoot 关闭安全文件根目录。
func closeFileRoot() {
	if err := file_util.Close(); err != nil {
		core.Logger.Errorf("安全文件根目录关闭失败: %v", err)
	}
}
