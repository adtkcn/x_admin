package cron

import "x_admin/app/cron/task"

// fixedTaskList 是系统级固定任务声明表：只描述"何时跑 + 跑哪个任务"，
// 业务实现在 task 子包，调度器维护任务（loadTasks）也在此统一装配。
// Code 留空时引擎自动用 ID 作为任务编码。
var fixedTaskList = []Task{
	{
		ID:   "loadTasks",
		Expr: DynamicSyncExpr,
		Desc: "拉取定时任务",
		Fn: func() error {
			loadDynamicTasks()
			return nil
		},
	},
	{
		ID:      "onlineCount",
		Expr:    "*/5 * * * * *",
		Desc:    "广播当前在线用户数",
		LockTTL: 3,
		Fn:      task.OnlineCount,
	},
	{
		ID:   "CollectAndPushServerInfo",
		Expr: "*/3 * * * * *",
		Desc: "收集服务器信息并推送到Redis",
		Fn:   task.CollectAndPushServerInfo,
	},
	{
		ID:      "DelMonitorErrorListThreeMonthAgo",
		Expr:    "0 0 1 * * *",
		Desc:    "删除三个月前的错误监控数据",
		LockTTL: 10,
		Fn:      task.DelMonitorErrorListThreeMonthAgo,
	},
	{
		ID:      "CleanChunkTmpDir",
		Expr:    "0 0 * * * *",
		Desc:    "清理过期的分片临时目录",
		LockTTL: 30,
		Fn:      task.CleanChunkTmpDir,
	},
	// 快路径：弹出到期表已过窗成员并置 IoT 设备离线。
	{
		ID:      "iotOfflineScan",
		Expr:    "*/5 * * * * *",
		Desc:    "弹出到期成员并置 IoT 设备离线",
		LockTTL: 25,
		Fn:      task.IotOfflineScan,
	},
	// 慢路径：全扫库侧在线设备，超窗置离线、缺失/过期 score 回填。
	{
		ID:      "iotOfflineSweep",
		Expr:    "0 */5 * * * *",
		Desc:    "IoT 离线判定慢路径与到期表重建",
		LockTTL: 240,
		Fn:      task.IotOfflineSweep,
	},
	// 配置为 0 表示永久保留，任务空转。
	{
		ID:      "iotDataClean",
		Expr:    "0 0 3 * * *",
		Desc:    "IoT 时序数据保留期清理",
		LockTTL: 600,
		Fn:      task.IotDataClean,
	},
	// 无观众时早退；LockTTL 仅防进程崩溃时锁卡死，执行完即解锁。
	{
		ID:      "iotScreenPush",
		Expr:    "*/2 * * * * *",
		Desc:    "IoT 大屏数值定时推送",
		LockTTL: 10,
		Fn:      task.IotScreenPush,
	},
}
