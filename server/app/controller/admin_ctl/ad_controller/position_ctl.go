package ad_controller

import (
	"github.com/gin-gonic/gin"
	"x_admin/app/schema/ad_schema"
	"x_admin/app/service/ad_service"
	"x_admin/core/request"
	"x_admin/core/response"
)

// PositionHandler 广告位控制器
type PositionHandler struct{}

// @Summary		广告位列表
// @Description	分页获取广告位列表
// @Tags			ad-广告位
// @Param			token		header		string																	true	"token"
// @Param			pageNo		query		int																		false	"页码"
// @Param			pageSize	query		int																		false	"每页数量"
// @Param			keyword		query		string																	false	"编码/名称(模糊)"
// @Param			type		query		string																	false	"展示类型"
// @Param			status		query		string																	false	"状态: 0停用 1启用，不传=全部"
// @Success		200			{object}	response.Response{data=response.PageResp{lists=ad_schema.PositionResp}}	"成功"
// @Router			/api/admin/ad/position/list [get]
func (h PositionHandler) List(c *gin.Context) {
	req, errs := request.BindQuery[ad_schema.PositionListReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	lists, count, err := ad_service.PositionService.List(req.PageReq, req)
	response.SendJSON(c, response.Page(req.PageReq.PageNo, req.PageReq.PageSize, count, lists), err)
}

// @Summary		广告位全量
// @Description	表单下拉用：全部启用中的广告位
// @Tags			ad-广告位
// @Param			token	header		string												true	"token"
// @Success		200		{object}	response.Response{data=[]ad_schema.PositionResp}	"成功"
// @Router			/api/admin/ad/position/all [get]
func (h PositionHandler) All(c *gin.Context) {
	res, err := ad_service.PositionService.All()
	response.SendJSON(c, res, err)
}

// @Summary		广告位详情
// @Description	获取广告位详情
// @Tags			ad-广告位
// @Param			token	header		string											true	"token"
// @Param			id		query		string											true	"主键"
// @Success		200		{object}	response.Response{data=ad_schema.PositionResp}	"成功"
// @Router			/api/admin/ad/position/detail [get]
func (h PositionHandler) Detail(c *gin.Context) {
	req, errs := request.BindQuery[ad_schema.PositionDetailReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	res, err := ad_service.PositionService.Detail(req.ID)
	response.SendJSON(c, res, err)
}

// @Summary		广告位新增
// @Description	新增广告位
// @Tags			ad-广告位
// @Param			token	header		string							true	"token"
// @Param			data	body		ad_schema.PositionAddReq		true	"新增参数"
// @Success		200		{object}	response.Response{data=string}	"成功"
// @Router			/api/admin/ad/position/add [post]
func (h PositionHandler) Add(c *gin.Context) {
	req, errs := request.BindBody[ad_schema.PositionAddReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	createId, e := ad_service.PositionService.Add(req)
	response.SendJSON(c, createId, e)
}

// @Summary		广告位编辑
// @Description	编辑广告位
// @Tags			ad-广告位
// @Param			token	header		string						true	"token"
// @Param			data	body		ad_schema.PositionEditReq	true	"编辑参数"
// @Success		200		{object}	response.Response			"成功"
// @Router			/api/admin/ad/position/edit [post]
func (h PositionHandler) Edit(c *gin.Context) {
	req, errs := request.BindBody[ad_schema.PositionEditReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, ad_service.PositionService.Edit(req))
}

// @Summary		广告位删除
// @Description	删除广告位（存在素材时禁止删除）
// @Tags			ad-广告位
// @Param			token	header		string						true	"token"
// @Param			data	body		ad_schema.PositionDelReq	true	"删除参数"
// @Success		200		{object}	response.Response			"成功"
// @Router			/api/admin/ad/position/del [post]
func (h PositionHandler) Del(c *gin.Context) {
	req, errs := request.BindBody[ad_schema.PositionDelReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, ad_service.PositionService.Del(req.ID))
}
