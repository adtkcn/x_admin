package cron

import (
	"fmt"
	"runtime/debug"
	"sort"
	"sync"
	"time"

	"x_admin/core"
	"x_admin/util"

	"github.com/robfig/cron/v3"
)

// cronParser 支持 6 位秒级表达式及 @every 等描述符。
// 单独保留一份用于注册前校验，避免坏表达式替换掉旧任务后才报错。
var cronParser = cron.NewParser(cron.Second | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)

// taskMeta 保存任务的调度信息，供启动横幅与运行日志使用。
type taskMeta struct {
	id      cron.EntryID
	expr    string
	code    string
	desc    string
	lockTTL uint
}

// TaskStats 是单个任务的执行统计快照。
type TaskStats struct {
	Runs      uint64
	Successes uint64
	Failures  uint64
	Skipped   uint64
	Total     time.Duration
	LastAt    time.Time
	LastErr   string
}

// CronManager 调度引擎：同一实例可同时承载固定任务和动态任务。
// 仅依赖 cron.Task，不感知任何业务 service。
type CronManager struct {
	name    string
	cron    *cron.Cron
	mu      sync.RWMutex
	tasks   map[string]taskMeta
	statsMu sync.RWMutex
	stats   map[string]*TaskStats
	started bool
}

// NewCronManager 创建任务管理器，name 用于区分调度器的日志与锁命名空间。
func NewCronManager(name string) *CronManager {
	return &CronManager{
		name:  name,
		cron:  cron.New(cron.WithParser(cronParser)),
		tasks: make(map[string]taskMeta),
		stats: make(map[string]*TaskStats),
	}
}

func taskLabel(code, desc string) string {
	if desc == "" || desc == code {
		return code
	}
	return code + "(" + desc + ")"
}

func validateTask(t Task) error {
	if t.ID == "" {
		return fmt.Errorf("任务ID不能为空")
	}
	if t.Expr == "" {
		return fmt.Errorf("任务 %s 的 Cron 表达式不能为空", t.ID)
	}
	if t.Fn == nil {
		return fmt.Errorf("任务 %s 的执行函数不能为空", t.ID)
	}
	if _, err := cronParser.Parse(t.Expr); err != nil {
		return fmt.Errorf("任务 %s 的 Cron 表达式 %q 无效: %w", t.ID, t.Expr, err)
	}
	return nil
}

// addLocked 在已持锁状态下注册单个任务，返回其调度元信息。
func (tm *CronManager) addLocked(t Task) (taskMeta, error) {
	meta := taskMeta{
		expr:    t.Expr,
		code:    t.Code,
		desc:    t.Desc,
		lockTTL: t.LockTTL,
	}
	if meta.code == "" {
		meta.code = t.ID
	}
	id, err := tm.cron.AddFunc(t.Expr, func() {
		tm.runTask(t.ID, meta, t.Fn)
	})
	if err != nil {
		return meta, err
	}
	meta.id = id
	return meta, nil
}

// AddTask 添加或更新单个任务；已存在同 ID 任务时先移除旧任务。
func (tm *CronManager) AddTask(t Task) error {
	if err := validateTask(t); err != nil {
		return err
	}
	tm.mu.Lock()
	defer tm.mu.Unlock()
	if old, exists := tm.tasks[t.ID]; exists {
		tm.cron.Remove(old.id)
	}
	meta, err := tm.addLocked(t)
	if err != nil {
		return fmt.Errorf("添加任务 %s 失败: %w", t.ID, err)
	}
	tm.tasks[t.ID] = meta
	core.Logger.Debugf("[Cron:%s] 任务 %s 已注册: %s (%s)", tm.name,
		taskLabel(meta.code, meta.desc), meta.expr, lockInfo(meta.lockTTL))
	return nil
}

// ReplaceTasks 原子替换全部任务：先全量校验，再单锁内创建全部新 entry，
// 全部成功后才移除旧任务并切换映射。任一步失败都不会破坏旧调度。
func (tm *CronManager) ReplaceTasks(tasks []Task) error {
	seen := make(map[string]bool, len(tasks))
	for _, t := range tasks {
		if err := validateTask(t); err != nil {
			return err
		}
		if seen[t.ID] {
			return fmt.Errorf("任务ID重复: %s", t.ID)
		}
		seen[t.ID] = true
	}

	tm.mu.Lock()
	defer tm.mu.Unlock()

	entries := make(map[string]taskMeta, len(tasks))
	created := make([]cron.EntryID, 0, len(tasks))
	for _, t := range tasks {
		meta, err := tm.addLocked(t)
		if err != nil {
			for _, id := range created {
				tm.cron.Remove(id)
			}
			return fmt.Errorf("添加任务 %s 失败: %w", t.ID, err)
		}
		created = append(created, meta.id)
		entries[t.ID] = meta
	}

	for _, old := range tm.tasks {
		tm.cron.Remove(old.id)
	}
	tm.tasks = entries

	tm.statsMu.Lock()
	for id := range tm.stats {
		if _, ok := entries[id]; !ok {
			delete(tm.stats, id)
		}
	}
	tm.statsMu.Unlock()

	core.Logger.Infof("[Cron:%s] 任务已整批替换，共 %d 个", tm.name, len(entries))
	return nil
}

// RemoveTask 删除任务。
func (tm *CronManager) RemoveTask(taskID string) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	meta, exists := tm.tasks[taskID]
	if !exists {
		return
	}
	tm.cron.Remove(meta.id)
	delete(tm.tasks, taskID)
	core.Logger.Debugf("[Cron:%s] 任务 %s 已移除", tm.name, taskLabel(meta.code, meta.desc))
}

func lockInfo(ttl uint) string {
	if ttl == 0 {
		return "无锁"
	}
	return fmt.Sprintf("锁%ds", ttl)
}

// runTask 为每次执行加上耗时统计、锁竞争处理和 panic 保护，
// 保证单个任务异常不会击穿调度器 goroutine。
func (tm *CronManager) runTask(id string, meta taskMeta, fn func() error) {
	start := time.Now()
	label := taskLabel(meta.code, meta.desc)
	skipped := false
	var taskErr error

	defer func() {
		elapsed := time.Since(start).Round(time.Microsecond)
		if r := recover(); r != nil {
			core.Logger.Errorf("[Cron:%s] 任务 %s 执行 panic: %v, 耗时 %s\n%s",
				tm.name, label, r, elapsed, debug.Stack())
			tm.record(id, false, fmt.Errorf("panic: %v", r), elapsed)
			return
		}
		if skipped {
			tm.record(id, true, nil, elapsed)
			return
		}
		tm.record(id, false, taskErr, elapsed)
		if taskErr != nil {
			core.Logger.Errorf("[Cron:%s] 任务 %s 执行失败，耗时 %s: %v", tm.name, label, elapsed, taskErr)
			return
		}
		core.Logger.Debugf("[Cron:%s] 任务 %s 执行完成，耗时 %s", tm.name, label, elapsed)
	}()

	if meta.lockTTL > 0 {
		// 锁 key 带 manager 名做命名空间，隔离 fixed/dynamic 的 ID 空间。
		lock := util.NewRedisLock("corn:"+tm.name+":"+id, time.Duration(meta.lockTTL)*time.Second)
		if !lock.Lock() {
			core.Logger.Warnf("[Cron:%s] 任务 %s 未获取分布式锁（竞争或 Redis 异常），跳过本次执行", tm.name, label)
			skipped = true
			return
		}
		defer func() {
			if err := lock.Unlock(); err != nil {
				core.Logger.Errorf("[Cron:%s] 任务 %s 解锁失败: %v", tm.name, label, err)
			}
		}()
	}

	taskErr = fn()
}

// record 更新单个任务的执行统计。统计与调度锁分离，避免阻塞调度。
func (tm *CronManager) record(id string, skipped bool, taskErr error, elapsed time.Duration) {
	tm.statsMu.Lock()
	defer tm.statsMu.Unlock()
	s, ok := tm.stats[id]
	if !ok {
		s = &TaskStats{}
		tm.stats[id] = s
	}
	if skipped {
		s.Skipped++
		return
	}
	s.Runs++
	s.Total += elapsed
	s.LastAt = time.Now()
	if taskErr != nil {
		s.Failures++
		s.LastErr = taskErr.Error()
		return
	}
	s.Successes++
	s.LastErr = ""
}

// Snapshot 返回全部任务的执行统计快照，便于运维接口或诊断日志读取。
func (tm *CronManager) Snapshot() map[string]TaskStats {
	tm.statsMu.RLock()
	defer tm.statsMu.RUnlock()
	out := make(map[string]TaskStats, len(tm.stats))
	for id, s := range tm.stats {
		out[id] = *s
	}
	return out
}

// Start 启动调度器，并打印已注册任务清单，便于启动时确认调度配置。
func (tm *CronManager) Start() {
	tm.mu.Lock()
	if tm.started {
		tm.mu.Unlock()
		core.Logger.Debugf("[Cron:%s] 调度器已启动，忽略重复启动", tm.name)
		return
	}
	tm.started = true
	metas := make([]taskMeta, 0, len(tm.tasks))
	for _, meta := range tm.tasks {
		metas = append(metas, meta)
	}
	tm.mu.Unlock()

	sort.Slice(metas, func(i, j int) bool { return metas[i].code < metas[j].code })

	core.Logger.Infof("========== [Cron:%s] 调度器已启动，共 %d 个任务 ==========", tm.name, len(metas))
	for _, meta := range metas {
		core.Logger.Infof("[Cron:%s]   - %s | %s | %s", tm.name,
			taskLabel(meta.code, meta.desc), meta.expr, lockInfo(meta.lockTTL))
	}

	tm.cron.Start()
}

// Stop 停止调度器；不再触发新任务，已在执行的任务不阻塞关闭流程。
// 注意：底层 cron 实例停止后不可重启，started 标记仅用于防止重复 Stop。
func (tm *CronManager) Stop() {
	tm.mu.Lock()
	if !tm.started {
		tm.mu.Unlock()
		return
	}
	tm.started = false
	tm.mu.Unlock()

	ctx := tm.cron.Stop()
	select {
	case <-ctx.Done():
		core.Logger.Infof("[Cron:%s] 调度器已停止", tm.name)
	case <-time.After(10 * time.Second):
		core.Logger.Warnf("[Cron:%s] 等待运行中任务超时，强制退出", tm.name)
	}
}
