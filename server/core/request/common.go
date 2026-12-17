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

// PageReq 分页请求参数
type PageReq struct {
	PageNo   int `form:"pageNo,default=1" validate:"omitempty,gte=1"`          // 页码
	PageSize int `form:"pageSize,default=20" validate:"omitempty,gt=0,lte=60"` // 每页大小
}

// paramErr 把入参绑定/校验错误统一翻译成参数校验业务错误。
// 提示文案放在 message 中，不占用 data，保持「失败响应不带数据」的约定。
func paramErr(err error) error {
	var errs validator.ValidationErrors
	if errors.As(err, &errs) {
		return errors.New(validation.ValidMsg(errs))
	}
	return errors.New(err.Error())
}

// BindJSON 绑定并校验 JSON body（用 ShouldBindBodyWith 缓存 body，允许后续重复读取）
func BindJSON(c *gin.Context, obj any) error {
	if err := c.ShouldBindBodyWith(obj, binding.JSON); err != nil {
		return paramErr(err)
	}
	return nil
}

// BindJSONArray 读取并解析 JSON 数组 body 到 obj（obj 需为切片指针）
func BindJSONArray(c *gin.Context, obj any) error {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return paramErr(err)
	}
	if err = json.Unmarshal(body, obj); err != nil {
		return paramErr(err)
	}
	return nil
}

// BindBody 按请求 Content-Type 自动绑定并校验（表单/JSON/query 等）
func BindBody(c *gin.Context, obj any) error {
	if err := c.ShouldBind(obj); err != nil {
		return paramErr(err)
	}
	return nil
}

// BindQuery 绑定并校验 URL query 参数
func BindQuery(c *gin.Context, obj any) error {
	if err := c.ShouldBindQuery(obj); err != nil {
		return paramErr(err)
	}
	return nil
}

// BindFile 绑定并校验 multipart 上传文件
func BindFile(c *gin.Context, name string) (*multipart.FileHeader, error) {
	file, err := c.FormFile(name)
	if err != nil {
		return nil, paramErr(err)
	}
	return file, nil
}
