package cron

import (
	"sync"

	"x_admin/core"
)

var (
	// Fixed 固定任务调度器：任务在 fixedTaskList 中静态声明。
	Fixed = NewCronManager("fixed")
	// Dynamic 动态任务调度器：任务由数据库同步。
	Dynamic = NewCronManager("dynamic")

	subscribeOnce sync.Once
)

// StartAll 装配并启动全部调度器。由应用启动流程显式调用，
// 需在 DB/Redis 等依赖就绪后执行，避免包初始化阶段隐式启动。
func StartAll() {
	subscribeOnce.Do(subscribeTaskChanges)
	if err := Fixed.ReplaceTasks(fixedTaskList); err != nil {
		core.Logger.Errorf("[Cron:fixed] 注册任务失败: %v", err)
	}
	Fixed.Start()
	Dynamic.Start()

	// 立即加载一次动态任务，不等第一次同步触发。
	loadDynamicTasks()
	core.Logger.Infof("[Cron:dynamic] 动态任务由 loadTasks 每10分钟从数据库同步")
}

// StopAll 停止全部调度器，供应用优雅关闭时调用。
func StopAll() {
	Fixed.Stop()
	Dynamic.Stop()
}
