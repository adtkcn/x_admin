package ad_controller

import (
	"github.com/gin-gonic/gin"
	"x_admin/app/schema/ad_schema"
	"x_admin/app/service/ad_service"
	"x_admin/core/request"
	"x_admin/core/response"
)

// ItemHandler 广告素材控制器（广告位子表）
type ItemHandler struct{}

// @Summary		广告素材列表
// @Description	按广告位分页获取素材列表
// @Tags			ad-广告素材
// @Param			token		header		string																true	"token"
// @Param			pageNo		query		int																	false	"页码"
// @Param			pageSize	query		int																	false	"每页数量"
// @Param			position_id	query		string																false	"广告位ID"
// @Param			title		query		string																false	"标题(模糊)"
// @Param			status		query		string																false	"状态: 0停用 1启用，不传=全部"
// @Success		200			{object}	response.Response{data=response.PageResp{lists=ad_schema.ItemResp}}	"成功"
// @Router			/api/admin/ad/position/item/list [get]
func (h ItemHandler) List(c *gin.Context) {
	req, errs := request.BindQuery[ad_schema.ItemListReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	lists, count, err := ad_service.ItemService.List(req.PageReq, req)
	response.SendJSON(c, response.Page(req.PageReq.PageNo, req.PageReq.PageSize, count, lists), err)
}

// @Summary		广告素材详情
// @Description	获取素材详情
// @Tags			ad-广告素材
// @Param			token	header		string										true	"token"
// @Param			id		query		string										true	"主键"
// @Success		200		{object}	response.Response{data=ad_schema.ItemResp}	"成功"
// @Router			/api/admin/ad/position/item/detail [get]
func (h ItemHandler) Detail(c *gin.Context) {
	req, errs := request.BindQuery[ad_schema.ItemDetailReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	res, err := ad_service.ItemService.Detail(req.ID)
	response.SendJSON(c, res, err)
}

// @Summary		广告素材新增
// @Description	新增广告素材
// @Tags			ad-广告素材
// @Param			token	header		string							true	"token"
// @Param			data	body		ad_schema.ItemAddReq			true	"新增参数"
// @Success		200		{object}	response.Response{data=string}	"成功"
// @Router			/api/admin/ad/position/item/add [post]
func (h ItemHandler) Add(c *gin.Context) {
	req, errs := request.BindBody[ad_schema.ItemAddReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	createId, e := ad_service.ItemService.Add(req)
	response.SendJSON(c, createId, e)
}

// @Summary		广告素材编辑
// @Description	编辑广告素材（归属广告位不随编辑变更）
// @Tags			ad-广告素材
// @Param			token	header		string					true	"token"
// @Param			data	body		ad_schema.ItemEditReq	true	"编辑参数"
// @Success		200		{object}	response.Response		"成功"
// @Router			/api/admin/ad/position/item/edit [post]
func (h ItemHandler) Edit(c *gin.Context) {
	req, errs := request.BindBody[ad_schema.ItemEditReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, ad_service.ItemService.Edit(req))
}

// @Summary		广告素材删除
// @Description	删除广告素材
// @Tags			ad-广告素材
// @Param			token	header		string					true	"token"
// @Param			data	body		ad_schema.ItemDelReq	true	"删除参数"
// @Success		200		{object}	response.Response		"成功"
// @Router			/api/admin/ad/position/item/del [post]
func (h ItemHandler) Del(c *gin.Context) {
	req, errs := request.BindBody[ad_schema.ItemDelReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, ad_service.ItemService.Del(req.ID))
}

// @Summary		广告素材拖拽排序
// @Description	按传入 id 顺序重排同一广告位下素材的排序
// @Tags			ad-广告素材
// @Param			token	header		string					true	"token"
// @Param			data	body		ad_schema.ItemSortReq	true	"排序参数"
// @Success		200		{object}	response.Response		"成功"
// @Router			/api/admin/ad/position/item/sort [post]
func (h ItemHandler) Sort(c *gin.Context) {
	req, errs := request.BindBody[ad_schema.ItemSortReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, ad_service.ItemService.Sort(req.Ids))
}
