package flow_controller

import (
	"github.com/gin-gonic/gin"
	. "x_admin/app/schema/flow_schema"
	"x_admin/app/service/flow_service"
	"x_admin/core/request"
	"x_admin/core/response"
)

type FlowTemplateHandler struct {
}

// @Summary	流程模板列表
// @Tags		flow_template-流程模板
// @Produce	json
// @Param		token					header		string																true	"token"
// @Param		pageNo					query		int																	true	"页码"
// @Param		pageSize				query		int																	true	"每页数量"
// @Param		flow_name				query		string																false	"流程名称"
// @Param		flow_group				query		int																	false	"流程分类"
// @Param		flow_remark				query		string																false	"流程描述"
// @Param		flow_form_data			query		string																false	"表单配置"
// @Param		flow_process_data		query		string																false	"流程配置"
// @Param		flow_process_data_list	query		string																false	"流程配置list数据"
// @Success	200						{object}	response.Response{data=response.PageResp{lists=[]FlowTemplateResp}}	"成功"
// @Router		/api/admin/flow/flow_template/list [get]
func (hd FlowTemplateHandler) List(c *gin.Context) {
	page, errs := request.BindQuery[request.PageReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	listReq, errs := request.BindQuery[FlowTemplateListReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	lists, count, err := flow_service.TemplateService.List(page, listReq)
	response.SendJSON(c, response.Page(page.PageNo, page.PageSize, count, lists), err)
}

// @Summary	流程模板列表-所有
// @Tags		flow_template-流程模板
// @Router		/api/admin/flow/flow_template/list_all [get]
func (hd FlowTemplateHandler) ListAll(c *gin.Context) {
	res, err := flow_service.TemplateService.ListAll()
	response.SendJSON(c, res, err)
}

// @Summary	流程模板详情
// @Tags		flow_template-流程模板
// @Produce	json
// @Param		token	header		string				true	"token"
// @Param		id		query		string				false	"模板id"
// @Success	200		{object}	FlowTemplateResp	"成功"
// @Router		/api/admin/flow/flow_template/detail [get]
func (hd FlowTemplateHandler) Detail(c *gin.Context) {
	detailReq, errs := request.BindQuery[FlowTemplateDetailReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	res, err := flow_service.TemplateService.Detail(detailReq.Id)
	response.SendJSON(c, res, err)
}

// @Summary	流程模板新增
// @Tags		flow_template-流程模板
// @Produce	json
// @Param		token	header		string							true	"token"
// @Param		data	body		FlowTemplateAddReq				true	"新增参数"
// @Success	200		{object}	response.Response{data=string}	"成功"
// @Router		/api/admin/flow/flow_template/add [post]
func (hd FlowTemplateHandler) Add(c *gin.Context) {
	addReq, errs := request.BindBody[FlowTemplateAddReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	createId, e := flow_service.TemplateService.Add(addReq)
	response.SendJSON(c, createId, e)
}

// @Summary	流程模板编辑
// @Tags		flow_template-流程模板
// @Produce	json
// @Param		token	header		string				true	"token"
// @Param		data	body		FlowTemplateEditReq	true	"编辑参数"
// @Success	200		{object}	response.Response	"成功"
// @Router		/api/admin/flow/flow_template/edit [post]
func (hd FlowTemplateHandler) Edit(c *gin.Context) {
	editReq, errs := request.BindBody[FlowTemplateEditReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, flow_service.TemplateService.Edit(editReq))
}

// @Summary	流程模板删除
// @Tags		flow_template-流程模板
// @Produce	json
// @Param		token	header		string				true	"token"
// @Param		id		body		string				true	"模板id"
// @Success	200		{object}	response.Response	"成功"
// @Router		/api/admin/flow/flow_template/del [post]
func (hd FlowTemplateHandler) Del(c *gin.Context) {
	delReq, errs := request.BindBody[FlowTemplateDelReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, flow_service.TemplateService.Del(delReq.Id))
}
