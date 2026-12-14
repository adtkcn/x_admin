package task

import "x_admin/app/service/iot_service/pipeline"

// IotOfflineScan 快路径：原子弹出到期表已过窗成员并置离线。
func IotOfflineScan() error {
	pipeline.ScanOffline()
	return nil
}

// IotOfflineSweep 慢路径：全扫库侧在线设备，超窗置离线、回填到期表。
func IotOfflineSweep() error {
	pipeline.SweepOffline()
	return nil
}

// IotDataClean 按保留期分批清理 IoT 时序历史。
func IotDataClean() error {
	pipeline.CleanData()
	return nil
}

// IotScreenPush 冲刷大屏数值脏集合并按区域房间推送。
func IotScreenPush() error {
	pipeline.PushScreenTick()
	return nil
}
