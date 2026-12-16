package response

import (
	"net/http"
	"x_admin/core/request"

	"github.com/gin-gonic/gin"
)

// PageResp 分页响应结构
type PageResp struct {
	Count    int64 `json:"count"`    // 总数
	PageNo   int   `json:"pageNo"`   // 当前页码
	PageSize int   `json:"pageSize"` // 每页数量
	Lists    any   `json:"lists"`    // 数据列表
}

// NewPageResp 由分页请求、总数与列表数据构造分页响应，供 controller 统一组装。
func NewPageResp(page request.PageReq, count int64, lists any) PageResp {
	return PageResp{
		PageNo:   page.PageNo,
		PageSize: page.PageSize,
		Count:    count,
		Lists:    lists,
	}
}

// Send 底层发送函数（HTTP 状态恒为 200，成败由 body.code 表达）
func Send(c *gin.Context, code int, msg string, data any) {
	c.JSON(http.StatusOK, Response{
		Code:    code,
		Message: msg,
		Data:    data,
	})
}

// Ok 成功响应快捷函数
func Ok(c *gin.Context, data ...any) {
	var respData any
	if len(data) > 0 {
		respData = data[0]
	}
	Send(c, Success.Code(), Success.Msg(), respData)
}

func NoRoute(c *gin.Context) {
	Send(c, 404, "请求接口不存在", nil)
}

// NotFound 404 错误
func NotFound(c *gin.Context, msg string) {
	Send(c, http.StatusNotFound, msg, nil)
}
