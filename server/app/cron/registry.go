package cron

import (
	"fmt"
	"time"
)

// Task 是任务的完整定义，同时承载调度配置（ID/Expr）与执行元信息。
// 固定任务直接声明；动态任务由 taskCatalog 模板经 Schedule 填充 ID/Expr 得到。
// Fn 返回 error，便于引擎统一记录失败与统计。
type Task struct {
	ID      string
	Expr    string
	Code    string // 留空时引擎用 ID 作为任务编码
	Desc    string
	LockTTL uint // 分布式锁过期秒数，0 表示不加锁
	Fn      func() error
}

// Schedule 返回设置了调度配置的任务副本，供动态任务从目录模板复制。
func (t Task) Schedule(id, expr string) Task {
	t.ID, t.Expr = id, expr
	return t
}

// taskCatalog 是可被数据库动态配置的任务目录。
// 前端 getTaskList 由此读取可选任务编码。
var taskCatalog = []Task{
	{
		Code:    "exampleTask",
		Desc:    "这是一个示例任务",
		LockTTL: 10,
		Fn: func() error {
			fmt.Println("执行示例任务: exampleTask")
			time.Sleep(3 * time.Second)
			return nil
		},
	},
}

// FindTask 按编码查找动态任务目录中的任务。
// 返回副本，避免调用方修改共享目录。
func FindTask(code string) *Task {
	for i := range taskCatalog {
		if taskCatalog[i].Code == code {
			task := taskCatalog[i]
			return &task
		}
	}
	return nil
}

// GetTaskList 返回可供前端选择的任务元信息列表。
func GetTaskList() (list []map[string]any) {
	for _, task := range taskCatalog {
		list = append(list, map[string]any{
			"lock_ttl":  task.LockTTL,
			"task_code": task.Code,
			"task_desc": task.Desc,
		})
	}
	return
}
