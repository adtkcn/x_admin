package fabu_controller

import (
	"github.com/gin-gonic/gin"
	"x_admin/app/schema/fabu_schema"
	"x_admin/app/service/fabu_service"
	"x_admin/core/request"
	"x_admin/core/response"
)

// FabuAppHandler 应用管理
type FabuAppHandler struct{}

func (h FabuAppHandler) List(c *gin.Context) {
	req, errs := request.BindQuery[fabu_schema.FabuAppListReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	res, err := fabu_service.AppService.List(req)
	response.SendJSON(c, res, err)
}

func (h FabuAppHandler) Del(c *gin.Context) {
	req, errs := request.BindBody[fabu_schema.FabuAppDelReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, fabu_service.AppService.Del(req.ID))
}
