package main

import (
	"context"

	app_cron "x_admin/app/cron"
	ad_model "x_admin/app/model/ad_model"
	fabu_model "x_admin/app/model/fabu_model"
	iot_model "x_admin/app/model/iot_model"
	"x_admin/app/model/user_model"
	"x_admin/app/queue"
	"x_admin/app/service/iot_service/pipeline"
	"x_admin/core"
	"x_admin/util"
	"x_admin/util/validation"
)

// bootstrap 启动阶段初始化，按依赖顺序分三层：
//
//	基础组件（校验器 / 依赖自检）→ 存储层（表结构）→ 后台任务（告警态 / 队列 / cron）。
//
// 微信 SDK、安全文件根由各包 init 自注册（由侧效应导入/包加载触发）。
func bootstrap(ctx context.Context) error {
	// 一、基础组件
	// 显式配置 gin 绑定校验器：注册 x_null 自定义类型 + 中文错误翻译。
	validation.Register()
	printRedisVersion()

	// 二、存储层
	autoMigrate()

	// 三、后台任务（依赖 DB/Redis 就绪）
	// 拉起消费前先重建告警运行态：服务停机期 Redis 活动态可能丢失，而库里仍「告警中」的
	// 记录只靠活动态才能收尾，不回灌则重启后恢复报文会永久卡在告警中。
	pipeline.RecoverAlertRuntime()

	// 基础全局队列实例由 core 包创建（见 core.Queue）。此处仅作为启动钩子拉起所有
	// 队列消费者（含 IoT 报文流水线），ctx 取消后 worker 优雅退出；必须在 AutoMigrate 之后
	// （IoT Sink 写 x_iot_device_data）。
	queue.Start(ctx)

	// 依赖（DB/Redis/队列）就绪后显式启动定时任务调度器。
	app_cron.StartAll()

	return nil
}

// printRedisVersion 启动打印 Redis 版本：确认连的是预期实例且 RESP3 协商可用
// （项目改动依赖 ZADD GT 等 Redis 6.2+ 语法，版本异常时可第一时间暴露）。
func printRedisVersion() {
	info := util.RedisUtil.Info("server")
	if v, ok := info["redis_version"]; ok {
		core.Logger.Infof("最低支持的Redis 6.2+，当前 Redis 版本: %s", v)
	} else {
		core.Logger.Warnf("未取到 Redis redis_version，请检查 Redis 连接")
	}
}

// autoMigrate 自动迁移业务表结构。
func autoMigrate() {
	core.AutoMigrate(
		&user_model.User{},
		&user_model.UserAuth{},
		&fabu_model.FabuApp{},
		&fabu_model.FabuAppVersion{},
		&fabu_model.FabuWgt{},
		&iot_model.IotProductCategory{},
		&iot_model.IotProduct{},
		&iot_model.IotRuleChain{},
		&iot_model.IotDeviceSpace{},
		&iot_model.IotDevice{},
		// 时序数据：本轮先用 MySQL 暂代 TDengine（iot.md 第四阶段接入后此表可下线）
		&iot_model.IotDeviceData{},
		// 告警历史：产品 goja 告警脚本 + 处理层状态机（持续/恢复）收敛成事件级记录
		&iot_model.IotAlertHistory{},
		// 广告管理：广告位(主) + 素材(子) 两表主从
		&ad_model.AdPosition{},
		&ad_model.AdPositionItem{},
	)
}
