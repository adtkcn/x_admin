package task

import (
	"strconv"
	"time"

	"x_admin/core"
	"x_admin/util"
)

// OnlineCount 广播在线用户数，并将最近一小时的数据写入 Redis。
func OnlineCount() error {
	count := core.Ws.GetOnlineCount()

	// 字符串拼接格式 "15:04:05,count"，避免 JSON 序列化开销；保留 720 条（1 小时）。
	record := time.Now().Format("15:04:05") + "," + strconv.Itoa(count)
	util.RedisUtil.RPush("onlineCount", []any{record}, 720)

	// 仅推送给首页在线人数房间，避免全局广播打扰无关连接。
	core.Ws.SendToRoom("onlineCount", "onlineCount", map[string]any{
		"count": count,
	})
	return nil
}
