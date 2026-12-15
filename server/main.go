package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	app_cron "x_admin/app/cron"
	"x_admin/config"
	"x_admin/core"
	"x_admin/routes"

	"github.com/gin-gonic/gin"
)

//	@description	x_admin后台管理系统
//	@termsOfService	http://x.adtk.cn

//	@contact.name	xh
//	@contact.url	http://x.adtk.cn
//	@contact.email	x@adtk.cn

// @license.name	MIT License
// @license.url	https://gitee.com/xiangheng/x_admin/blob/main/LICENSE
// @BasePath		/
func main() {
	// 根 context：捕获 SIGINT/SIGTERM，用于驱动全链路优雅关闭。
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	defer core.Logger.Sync() // 进程退出前 flush 日志缓冲

	// 一、启动：初始化各子系统并拉起后台消费者（队列 / cron / IoT 流水线）。
	if err := bootstrap(ctx); err != nil {
		return
	}

	// 二、运行：创建 HTTP server 并阻塞监听，直到收到关闭信号或运行期致命错误。
	server := newServer(routes.InitRouter())
	printDoc()
	serverStart(server, ctx, stop)

	// 三、关闭：按序释放全部资源。
	serverClose(server)
	core.Logger.Infof("服务已优雅关闭")
}

// newServer 初始化 HTTP server。
func newServer(router *gin.Engine) *http.Server {
	return &http.Server{
		Addr:           ":" + strconv.Itoa(config.AppConfig.Port),
		Handler:        router,
		ReadTimeout:    10 * time.Second,  // 从连接建立到读取完整请求头和 body 的最大时间
		WriteTimeout:   100 * time.Second, // 从读取完请求到写完响应的最大时间
		MaxHeaderBytes: 8192,              // 8KB，请求头最大字节数
	}
}

// printDoc 打印接口文档相关提示。
func printDoc() {
	fmt.Println("格式化文档注释:", "swag fmt")
	fmt.Println("生成文档:", "swag init")
	fmt.Printf("文档: http://localhost:%v/api/static/api/index.html\n", config.AppConfig.Port)
}

// serverStart 在独立 goroutine 中启动 HTTP 服务，主协程阻塞等待关闭信号或运行期致命错误。
// 收到关闭信号时先停掉后台派发（取消根 ctx + 停止 cron），避免关闭窗口期再触发新任务；
// 本函数返回后由 main 继续执行 serverClose 释放资源。
func serverStart(server *http.Server, ctx context.Context, stop context.CancelFunc) {
	serverErr := make(chan error, 1)
	go func() {
		core.Logger.Infof("HTTP 服务启动，监听 :%d", config.AppConfig.Port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	// 等待关闭信号或运行期致命错误。
	select {
	case err := <-serverErr:
		core.Logger.Errorf("HTTP 服务异常退出: %v", err)
	case <-ctx.Done():
		core.Logger.Infof("收到关闭信号，开始优雅关闭...")
		// 取消根 ctx（队列 worker / ASR588 监听器退出）+ 停止 cron 调度。
		stop()
		app_cron.StopAll() //停止派发新任务,所以放在这里
	}
}
