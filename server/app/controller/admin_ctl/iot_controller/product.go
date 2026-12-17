package iot_controller

import (
	"github.com/gin-gonic/gin"
	"x_admin/app/schema/iot_schema"
	"x_admin/app/service/iot_service"
	"x_admin/core/request"
	"x_admin/core/response"
)

// ProductHandler 产品控制器
type ProductHandler struct{}

// @Summary		产品列表
// @Description	分页获取产品列表
// @Tags			iot_product-产品
// @Param			token		header		string																	true	"token"
// @Param			pageNo		query		int																		false	"页码"
// @Param			pageSize	query		int																		false	"每页数量"
// @Param			name		query		string																	false	"产品名称"
// @Param			category_id	query		string																	false	"分类ID(含子分类)"
// @Param			is_stop		query		string																	false	"是否停用: 0正常 1停用，不传=全部"
// @Success		200			{object}	response.Response{data=response.PageResp{lists=iot_schema.ProductResp}}	"成功"
// @Router			/api/admin/iot/product/list [get]
func (h ProductHandler) List(c *gin.Context) {
	page, errs := request.BindQuery[request.PageReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	req, errs := request.BindQuery[iot_schema.ProductListReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	lists, count, err := iot_service.ProductService.List(page, req)
	response.SendJSON(c, response.Page(page.PageNo, page.PageSize, count, lists), err)
}

// @Summary		产品所有
// @Description	获取所有启用产品(供设备表单下拉)
// @Tags			iot_product-产品
// @Param			token	header		string												true	"token"
// @Success		200		{object}	response.Response{data=[]iot_schema.ProductResp}	"成功"
// @Router			/api/admin/iot/product/all [get]
func (h ProductHandler) All(c *gin.Context) {
	res, err := iot_service.ProductService.All()
	response.SendJSON(c, res, err)
}

// @Summary		产品详情
// @Description	获取产品详情
// @Tags			iot_product-产品
// @Param			token	header		string											true	"token"
// @Param			id		query		string											true	"主键"
// @Success		200		{object}	response.Response{data=iot_schema.ProductResp}	"成功"
// @Router			/api/admin/iot/product/detail [get]
func (h ProductHandler) Detail(c *gin.Context) {
	req, errs := request.BindQuery[iot_schema.ProductDetailReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	res, err := iot_service.ProductService.Detail(req.ID)
	response.SendJSON(c, res, err)
}

// @Summary		产品新增
// @Description	新增产品
// @Tags			iot_product-产品
// @Param			token	header		string							true	"token"
// @Param			data	body		iot_schema.ProductAddReq		true	"新增参数"
// @Success		200		{object}	response.Response{data=string}	"成功"
// @Router			/api/admin/iot/product/add [post]
func (h ProductHandler) Add(c *gin.Context) {
	req, errs := request.BindBody[iot_schema.ProductAddReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	createId, e := iot_service.ProductService.Add(req)
	response.SendJSON(c, createId, e)
}

// @Summary		产品编辑
// @Description	编辑产品
// @Tags			iot_product-产品
// @Param			token	header		string						true	"token"
// @Param			data	body		iot_schema.ProductEditReq	true	"编辑参数"
// @Success		200		{object}	response.Response			"成功"
// @Router			/api/admin/iot/product/edit [post]
func (h ProductHandler) Edit(c *gin.Context) {
	req, errs := request.BindBody[iot_schema.ProductEditReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, iot_service.ProductService.Edit(req))
}

// @Summary		产品删除
// @Description	删除产品
// @Tags			iot_product-产品
// @Param			token	header		string						true	"token"
// @Param			data	body		iot_schema.ProductDelReq	true	"删除参数"
// @Success		200		{object}	response.Response			"成功"
// @Router			/api/admin/iot/product/del [post]
func (h ProductHandler) Del(c *gin.Context) {
	req, errs := request.BindBody[iot_schema.ProductDelReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, iot_service.ProductService.Del(req.ID))
}
