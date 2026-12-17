package response

import (
	"net/http"
	"strconv"
	"x_admin/core"

	"github.com/gin-gonic/gin"
)

// Response 统一响应结构
type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// 预定义响应类型
var (
	Success           = Response{Code: 200, Message: "成功"}
	Failed            = Response{Code: 300, Message: "失败"}
	ParamsValidError  = Response{Code: 310, Message: "参数校验错误"}
	LoginAccountError = Response{Code: 330, Message: "登录账号或密码错误"}
	LoginDisableError = Response{Code: 331, Message: "登录账号已被禁用了"}
	TokenEmpty        = Response{Code: 332, Message: "token参数为空"}
	TokenInvalid      = Response{Code: 333, Message: "登录失效"}
	NoPermission      = Response{Code: 403, Message: "无相关权限"}
	Request404Error   = Response{Code: 404, Message: "请求接口不存在"}
	SystemError       = Response{Code: 500, Message: "系统错误"}
)

// Error 实现 error 接口
func (rt Response) Error() string {
	return strconv.Itoa(rt.Code) + ":" + rt.Message
}

// SetMessage 设置消息
func (rt Response) SetMessage(Message string) Response {
	rt.Message = Message
	return rt
}

// GetCode 获取状态码
func (rt Response) GetCode() int {
	return rt.Code
}

// GetMessage 获取消息
func (rt Response) GetMessage() string {
	return rt.Message
}

// ========== 统一出口 ==========
//
// 约定一：业务响应的 HTTP 状态码恒为 200，成败一律以 body.code 表达。
// 约定二：失败响应不携带 data，避免把中间数据混入错误结果。
// 约定三：未识别的错误只落日志，对外统一返回系统错误文案，不暴露内部细节。

// Send 底层发送函数（HTTP 状态恒为 200，成败由 body.code 表达）
func Send(c *gin.Context, code int, msg string, data any) {
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: msg,
		Data:    data,
	})
}

// SendJSON 统一出口：err == nil 时返回 data，否则把 err 翻译成业务响应。
func SendJSON(c *gin.Context, data any, err error) {
	if err == nil {
		Send(c, Success.GetCode(), Success.GetMessage(), data)
		return
	}
	// 挂到 gin 的错误链上，供操作日志等中间件感知本次请求的失败原因
	_ = c.Error(err)
	code, msg, needLog := Resolve(err)
	if needLog {
		core.Logger.Error("Response Error: " + err.Error())
	}
	Send(c, code, msg, data)
}

// Fail 直接发送失败响应，接受 Response 或普通 error，用于中间件等非 service 场景
func SendFail(c *gin.Context, err error) {
	SendJSON(c, nil, err)
}

// IsFail 守卫式出口：err != nil 时直接响应失败并返回 true。
func IsFail(c *gin.Context, err error) bool {
	if err == nil {
		return false
	}
	SendJSON(c, nil, err)
	return true
}

// IsBindFail 参数绑定守卫：errs 非空时以 ParamsValidError 响应，并在 data 中返回错误列表。
// 与 IsFail 的区别是入参为绑定函数返回的 []string，失败时 message 固定为「参数校验错误」，
// 由前端根据 data 中的列表自行决定展示方式。
func IsBindFail(c *gin.Context, errs []string) bool {
	if len(errs) == 0 {
		return false
	}
	SendJSON(c, errs, ParamsValidError)
	return true
}

// NotFound 404 错误
func NotFound(c *gin.Context, msg string) {
	Send(c, http.StatusNotFound, msg, nil)
}
