package fabu_controller

import (
	"github.com/gin-gonic/gin"
	"x_admin/app/schema/fabu_schema"
	"x_admin/app/service/fabu_service"
	"x_admin/core/request"
	"x_admin/core/response"
)

// FabuWgtHandler 热更新包(wgt)管理
type FabuWgtHandler struct{}

func (h FabuWgtHandler) List(c *gin.Context) {
	req, errs := request.BindQuery[fabu_schema.FabuWgtListReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	res, err := fabu_service.WgtService.List(req)
	response.SendJSON(c, res, err)
}

func (h FabuWgtHandler) Upload(c *gin.Context) {
	req, errs := request.BindBody[fabu_schema.FabuWgtUploadReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, fabu_service.WgtService.Upload(req))
}

func (h FabuWgtHandler) Release(c *gin.Context) {
	req, errs := request.BindBody[fabu_schema.FabuWgtReleaseReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, fabu_service.WgtService.Release(req))
}

func (h FabuWgtHandler) Del(c *gin.Context) {
	req, errs := request.BindBody[fabu_schema.FabuWgtDelReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, fabu_service.WgtService.Del(req.ID))
}
