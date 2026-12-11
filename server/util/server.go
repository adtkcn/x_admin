package util

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
	"x_admin/config"
	"x_admin/core"
	"x_admin/util/parse"

	"github.com/shirou/gopsutil/cpu"
	"github.com/shirou/gopsutil/disk"
	"github.com/shirou/gopsutil/host"
	"github.com/shirou/gopsutil/mem"
	"github.com/shirou/gopsutil/process"
)

var ServerUtil = serverUtil{}

// serverUtil 服务器信息获取工具
type serverUtil struct{}

var (
	coresOnce    sync.Once
	logicalCores int

	samplerOnce sync.Once
	cpuMu       sync.RWMutex
	cpuUsage    float64
)

// startCpuSampler 启动一次后台 CPU 采样：每秒非阻塞取一次增量，
// 避免监控任务里用 cpu.Percent(time.Second) 同步等待一整秒。
func startCpuSampler() {
	samplerOnce.Do(func() {
		// 首次调用只建立基线，返回值无参考意义
		_, _ = cpu.Percent(0, false)
		go func() {
			ticker := time.NewTicker(time.Second)
			defer ticker.Stop()
			for range ticker.C {
				percentages, err := cpu.Percent(0, false)
				if err != nil {
					core.Logger.Debugf("后台采集 CPU 使用率失败: %v", err)
					continue
				}
				if len(percentages) == 0 {
					continue
				}
				usage := ToolsUtil.Round(percentages[0], 2)
				cpuMu.Lock()
				cpuUsage = usage
				cpuMu.Unlock()
			}
		}()
	})
}

// GetFmtSize 按照正确的格式缩放字节
func (su serverUtil) GetFmtSize(data uint64) string {
	var factor float64 = 1024
	res := float64(data)
	for _, unit := range []string{"", "K", "M", "G", "T", "P"} {
		if res < factor {
			return fmt.Sprintf("%.2f%sB", res, unit)
		}
		res /= factor
	}
	return fmt.Sprintf("%.2f%sB", res, "P")
}

// GetFmtTime 格式化显示时间 (毫秒)
func (su serverUtil) GetFmtTime(ms int64) (res string) {
	rem := ms / 1000
	days, rem := rem/86400, rem%86400
	hours, rem := rem/3600, rem%3600
	minutes := rem / 60
	res = strconv.FormatInt(minutes, 10) + "分钟"
	if hours > 0 {
		res = strconv.FormatInt(hours, 10) + "小时" + res
	}
	if days > 0 {
		res = strconv.FormatInt(days, 10) + "天" + res
	}
	return res
}

// GetCpuInfo 获取CPU信息（逻辑核心数 + 最近一秒的使用率），直接读后台采样缓存，不阻塞调用方。
func (su serverUtil) GetCpuInfo() map[string]any {
	coresOnce.Do(func() {
		cnt, err := cpu.Counts(true)
		if err != nil {
			core.Logger.Errorf("GetCpuInfo Counts err: err=[%+v]", err)
			return
		}
		logicalCores = cnt
	})
	startCpuSampler()

	cpuMu.RLock()
	usage := cpuUsage
	cpuMu.RUnlock()

	return map[string]any{
		"cpu_num": logicalCores,
		"usage":   usage,
	}
}

// GetMemInfo 获取内存信息
func (su serverUtil) GetMemInfo() (data map[string]any) {
	number := math.Pow(1024, 3)
	vm, err := mem.VirtualMemory()
	if err != nil {
		core.Logger.Errorf("GetMemInfo VirtualMemory err: err=[%+v]", err)
		return data
	}
	return map[string]any{
		"total": ToolsUtil.Round(float64(vm.Total)/number, 2),
		"used":  ToolsUtil.Round(float64(vm.Used)/number, 2),
		"free":  ToolsUtil.Round(float64(vm.Available)/number, 2),
		"usage": ToolsUtil.Round(vm.UsedPercent, 2),
	}
}

// GetSysInfo 获取服务器信息
func (su serverUtil) GetSysInfo() (data map[string]any) {
	infoStat, err := host.Info()
	if err != nil {
		core.Logger.Errorf("GetSysInfo Info err: err=[%+v]", err)
		return data
	}
	pwd, err := os.Getwd()
	if err != nil {
		core.Logger.Errorf("GetSysInfo Getwd err: err=[%+v]", err)
		return data
	}
	return map[string]any{
		"computerName": infoStat.Hostname,
		"computerIp":   parse.GetHostIp(),
		"userDir":      pwd,
		"osName":       infoStat.OS,
		"osArch":       infoStat.KernelArch,
	}
}

// GetDiskInfo 获取应用所在磁盘信息（当前工作目录所在分区）
func (su serverUtil) GetDiskInfo() (data map[string]any) {
	pwd, err := os.Getwd()
	if err != nil {
		core.Logger.Errorf("GetDiskInfo Getwd err: err=[%+v]", err)
		return data
	}
	usage, uErr := disk.Usage(pwd)
	if uErr != nil {
		core.Logger.Errorf("GetDiskInfo Usage err: err=[%+v]", uErr)
		return data
	}
	data = map[string]any{
		"dirName":  pwd,
		"typeName": usage.Fstype,
		"total":    su.GetFmtSize(usage.Total),
		"free":     su.GetFmtSize(usage.Free),
		"used":     su.GetFmtSize(usage.Used),
		"usage":    ToolsUtil.Round(usage.UsedPercent, 2),
	}
	return data
}

// GetGoInfo 获取Go环境及服务信息
func (su serverUtil) GetGoInfo() (data map[string]any) {
	number := math.Pow(1024, 2)
	curProc, err := process.NewProcess(int32(os.Getpid()))
	if err != nil {
		core.Logger.Errorf("GetGoInfo NewProcess err: err=[%+v]", err)
		return data
	}
	memInfo, err := curProc.MemoryInfo()
	if err != nil {
		core.Logger.Errorf("GetGoInfo MemoryInfo err: err=[%+v]", err)
		return data
	}
	startTime, err := curProc.CreateTime()
	if err != nil {
		core.Logger.Errorf("GetGoInfo CreateTime err: err=[%+v]", err)
		return data
	}
	return map[string]any{
		"name":      "Go",
		"version":   runtime.Version(),
		"home":      os.Args[0],
		"inputArgs": fmt.Sprintf("[%s]", strings.Join(os.Args[1:], ", ")),
		"total":     ToolsUtil.Round(float64(memInfo.VMS)/number, 2),
		"max":       ToolsUtil.Round(float64(memInfo.VMS)/number, 2),
		"free":      ToolsUtil.Round((float64(memInfo.VMS-memInfo.RSS))/number, 2),
		"usage":     ToolsUtil.Round(float64(memInfo.RSS)/number, 2),
		"runTime":   su.GetFmtTime(time.Now().UnixMilli() - startTime),
		"startTime": time.UnixMilli(startTime).Format(config.ConstantConfig.TimeFormat),
	}
}
