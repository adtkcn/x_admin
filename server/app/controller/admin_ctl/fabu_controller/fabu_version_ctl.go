package fabu_controller

import (
	"github.com/gin-gonic/gin"
	"x_admin/app/schema/fabu_schema"
	"x_admin/app/service/fabu_service"
	"x_admin/core/request"
	"x_admin/core/response"
)

// FabuVersionHandler 版本管理
type FabuVersionHandler struct{}

func (h FabuVersionHandler) List(c *gin.Context) {
	req, errs := request.BindQuery[fabu_schema.FabuVersionListReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	res, err := fabu_service.VersionService.List(req)
	response.SendJSON(c, res, err)
}

func (h FabuVersionHandler) Upload(c *gin.Context) {
	req, errs := request.BindBody[fabu_schema.FabuVersionUploadReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	res, e := fabu_service.VersionService.Upload(req)
	response.SendJSON(c, res, e)
}

func (h FabuVersionHandler) Release(c *gin.Context) {
	req, errs := request.BindBody[fabu_schema.FabuVersionReleaseReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, fabu_service.VersionService.Release(req.AppId, req.ID))
}

func (h FabuVersionHandler) Cancel(c *gin.Context) {
	req, errs := request.BindBody[fabu_schema.FabuVersionReleaseReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, fabu_service.VersionService.Cancel(req.AppId, req.ID))
}

func (h FabuVersionHandler) Gray(c *gin.Context) {
	req, errs := request.BindBody[fabu_schema.FabuVersionGrayReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, fabu_service.VersionService.Gray(req.AppId, req.ID, req.Gray))
}

func (h FabuVersionHandler) UpdateMode(c *gin.Context) {
	req, errs := request.BindBody[fabu_schema.FabuVersionUpdateModeReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, fabu_service.VersionService.UpdateMode(req.AppId, req.ID, req.UpdateMode))
}

func (h FabuVersionHandler) Del(c *gin.Context) {
	req, errs := request.BindBody[fabu_schema.FabuVersionDelReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, fabu_service.VersionService.Del(req.AppId, req.ID))
}
