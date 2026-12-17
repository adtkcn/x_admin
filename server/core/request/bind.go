package request

import (
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"x_admin/util/validation"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// paramErr 把入参绑定/校验错误统一翻译成参数校验业务错误。
// 提示文案放在 message 中，不占用 data，保持「失败响应不带数据」的约定。
func paramErr(err error) []string {
	var errs validator.ValidationErrors
	if errors.As(err, &errs) {
		return validation.ValidMessages(errs)
	}

	return []string{err.Error()}
}

// BindJSON 绑定并校验 JSON body。
// 使用 ShouldBindBodyWith 缓存 body，允许后续重复读取（如日志中间件再次消费 body）。
func BindJSON[T any](c *gin.Context) (T, []string) {
	var req T
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		return req, paramErr(err)
	}
	return req, nil
}

// BindJSONArray 读取并解析 JSON 数组 body。
func BindJSONArray[T any](c *gin.Context) ([]T, []string) {
	var list []T
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return nil, paramErr(err)
	}
	if err = json.Unmarshal(body, &list); err != nil {
		return nil, paramErr(err)
	}
	return list, nil
}

// BindBody 按请求 Content-Type 自动绑定并校验（表单/JSON/query 等）。
func BindBody[T any](c *gin.Context) (T, []string) {
	var req T
	if err := c.ShouldBind(&req); err != nil {
		return req, paramErr(err)
	}
	return req, nil
}

// BindQuery 绑定并校验 URL query 参数。
func BindQuery[T any](c *gin.Context) (T, []string) {
	var req T
	if err := c.ShouldBindQuery(&req); err != nil {
		return req, paramErr(err)
	}
	return req, nil
}

// BindFile 绑定 multipart 上传文件（返回 *multipart.FileHeader，不适合泛型化，保持原样）。
func BindFile(c *gin.Context, name string) (*multipart.FileHeader, []string) {
	file, err := c.FormFile(name)
	if err != nil {
		return nil, paramErr(err)
	}
	return file, nil
}
