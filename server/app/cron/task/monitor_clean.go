package task

import (
	"x_admin/app/service/monitor_service"
	"x_admin/core"
)

// DelMonitorErrorListThreeMonthAgo 删除三个月前的错误监控数据。
func DelMonitorErrorListThreeMonthAgo() error {
	if err := monitor_service.MonitorErrorListService.DelThreeMonthAgo(); err != nil {
		core.Logger.Error("删除三个月前的错误监控数据失败", err)
		return err
	}
	return nil
}
