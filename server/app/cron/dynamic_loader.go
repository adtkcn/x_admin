package cron

import (
	"x_admin/app/schema/system_schema"
	"x_admin/app/service/cron_service"
	"x_admin/core"

	"github.com/adtkcn/x_null"
)

// DynamicSyncExpr 动态任务从数据库同步的周期（每 10 分钟第 40 秒）。
// 由 fixed 调度器中的 loadTasks 任务承载，周期只在此处定义。
const DynamicSyncExpr = "40 */10 * * * *"

// subscribeTaskChanges 订阅任务变更事件，即时触发动态任务重载。
// 事件总线在订阅循环内同步分发，重载放到独立 goroutine 以免阻塞其他事件。
func subscribeTaskChanges() {
	if core.Emit == nil {
		return
	}
	core.Emit.On(cron_service.BusEvtTaskChanged, func(p []byte) {
		go loadDynamicTasks()
	})
}

// loadDynamicTasks 从数据库加载启用状态的任务，整批替换动态调度器中的任务。
func loadDynamicTasks() {
	// 统一兜底：事件、定时、启动三条调用路径都不因单次异常击穿。
	defer func() {
		if r := recover(); r != nil {
			core.Logger.Errorf("[Cron:dynamic] 重载 panic: %v", r)
		}
	}()

	allList, err := cron_service.SystemCornService.ListAll(system_schema.SystemCornListReq{
		Status: x_null.NewInt64(1),
	})
	if err != nil {
		core.Logger.Errorf("[Cron:dynamic] 加载任务失败: %v", err)
		return
	}

	tasks := make([]Task, 0, len(allList))
	for _, row := range allList {
		if row.Status.ValueOrZero() == 0 {
			continue
		}
		t := FindTask(row.TaskCode.ValueOrZero())
		if t == nil {
			continue
		}
		tasks = append(tasks, t.Schedule(row.Id, row.CornExpr.ValueOrZero()))
	}

	if err := Dynamic.ReplaceTasks(tasks); err != nil {
		core.Logger.Errorf("[Cron:dynamic] 添加任务失败: %v", err)
		return
	}
	core.Logger.Infof("[Cron:dynamic] 已从数据库同步 %d 个任务", len(tasks))
}
