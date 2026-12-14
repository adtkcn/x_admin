package task

import (
	"x_admin/app/service/monitor_service"
	"x_admin/core"
)

// CollectAndPushServerInfo 采集服务器信息并推送到 Redis。
func CollectAndPushServerInfo() error {
	if err := monitor_service.MonitorServerService.CollectAndPushServerInfo(); err != nil {
		core.Logger.Error("收集服务器信息并推送到Redis失败", err)
		return err
	}
	return nil
}
