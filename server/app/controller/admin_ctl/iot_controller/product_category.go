package iot_controller

import (
	"github.com/gin-gonic/gin"
	"x_admin/app/schema/iot_schema"
	"x_admin/app/service/iot_service"
	"x_admin/core/request"
	"x_admin/core/response"
)

// ProductCategoryHandler 产品分类控制器
type ProductCategoryHandler struct{}

// @Summary		产品分类所有
// @Description	获取所有产品分类(树形,不分页)
// @Tags			iot_productCategory-产品分类
// @Param			token	header		string														true	"token"
// @Success		200		{object}	response.Response{data=[]iot_schema.ProductCategoryResp}	"成功"
// @Router			/api/admin/iot/productCategory/all [get]
func (h ProductCategoryHandler) All(c *gin.Context) {
	res, err := iot_service.ProductCategoryService.All()
	response.SendJSON(c, res, err)
}

// @Summary		产品分类详情
// @Description	获取产品分类详情
// @Tags			iot_productCategory-产品分类
// @Param			token	header		string													true	"token"
// @Param			id		query		string													true	"主键"
// @Success		200		{object}	response.Response{data=iot_schema.ProductCategoryResp}	"成功"
// @Router			/api/admin/iot/productCategory/detail [get]
func (h ProductCategoryHandler) Detail(c *gin.Context) {
	req, errs := request.BindQuery[iot_schema.ProductCategoryDetailReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	res, err := iot_service.ProductCategoryService.Detail(req.ID)
	response.SendJSON(c, res, err)
}

// @Summary		产品分类新增
// @Description	新增产品分类
// @Tags			iot_productCategory-产品分类
// @Param			token	header		string								true	"token"
// @Param			data	body		iot_schema.ProductCategoryAddReq	true	"新增参数"
// @Success		200		{object}	response.Response{data=string}		"成功"
// @Router			/api/admin/iot/productCategory/add [post]
func (h ProductCategoryHandler) Add(c *gin.Context) {
	req, errs := request.BindBody[iot_schema.ProductCategoryAddReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	createId, e := iot_service.ProductCategoryService.Add(req)
	response.SendJSON(c, createId, e)
}

// @Summary		产品分类编辑
// @Description	编辑产品分类
// @Tags			iot_productCategory-产品分类
// @Param			token	header		string								true	"token"
// @Param			data	body		iot_schema.ProductCategoryEditReq	true	"编辑参数"
// @Success		200		{object}	response.Response					"成功"
// @Router			/api/admin/iot/productCategory/edit [post]
func (h ProductCategoryHandler) Edit(c *gin.Context) {
	req, errs := request.BindBody[iot_schema.ProductCategoryEditReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, iot_service.ProductCategoryService.Edit(req))
}

// @Summary		产品分类删除
// @Description	删除产品分类
// @Tags			iot_productCategory-产品分类
// @Param			token	header		string								true	"token"
// @Param			data	body		iot_schema.ProductCategoryDelReq	true	"删除参数"
// @Success		200		{object}	response.Response					"成功"
// @Router			/api/admin/iot/productCategory/del [post]
func (h ProductCategoryHandler) Del(c *gin.Context) {
	req, errs := request.BindBody[iot_schema.ProductCategoryDelReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, iot_service.ProductCategoryService.Del(req.ID))
}

// @Summary		产品分类排序
// @Description	同级产品分类拖拽排序
// @Tags			iot_productCategory-产品分类
// @Param			token	header		string								true	"token"
// @Param			data	body		iot_schema.ProductCategorySortReq	true	"排序参数"
// @Success		200		{object}	response.Response					"成功"
// @Router			/api/admin/iot/productCategory/sort [post]
func (h ProductCategoryHandler) Sort(c *gin.Context) {
	req, errs := request.BindBody[iot_schema.ProductCategorySortReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, iot_service.ProductCategoryService.Sort(req.Ids))
}
