package system_controller

import (
	"github.com/gin-gonic/gin"
	"x_admin/app/schema/system_schema"
	"x_admin/app/service/system_service"
	"x_admin/core/request"
	"x_admin/core/response"
)

// DeptHandler 部门控制器
type DeptHandler struct{}

// @Summary		部门所有
// @Description	获取所有部门列表(不分页)
// @Tags			system_dept-部门
// @Param			token	header		string														true	"token"
// @Success		200		{object}	response.Response{data=[]system_schema.SystemAuthDeptResp}	"成功"
// @Router			/api/admin/system/dept/all [get]
func (dh DeptHandler) All(c *gin.Context) {
	res, err := system_service.DeptService.All()
	response.SendJSON(c, res, err)
}

// @Summary		部门列表
// @Description	获取部门列表
// @Tags			system_dept-部门
// @Param			token	header		string														true	"token"
// @Param			name	query		string														false	"部门名称"
// @Param			is_stop	query		int8														false	"是否停用: [0=否, 1=是]"
// @Success		200		{object}	response.Response{data=[]system_schema.SystemAuthDeptResp}	"成功"
// @Router			/api/admin/system/dept/list [get]
func (dh DeptHandler) List(c *gin.Context) {
	listReq, errs := request.BindQuery[system_schema.SystemAuthDeptListReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	res, err := system_service.DeptService.List(listReq)
	response.SendJSON(c, res, err)
}

// @Summary		部门详情
// @Description	获取部门详情
// @Tags			system_dept-部门
// @Param			token	header		string														true	"token"
// @Param			id		query		string														true	"主键"
// @Success		200		{object}	response.Response{data=system_schema.SystemAuthDeptResp}	"成功"
// @Router			/api/admin/system/dept/detail [get]
func (dh DeptHandler) Detail(c *gin.Context) {
	detailReq, errs := request.BindQuery[system_schema.SystemAuthDeptDetailReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	res, err := system_service.DeptService.Detail(detailReq.ID)
	response.SendJSON(c, res, err)
}

// @Summary		部门新增
// @Description	新增部门
// @Tags			system_dept-部门
// @Param			token	header		string								true	"token"
// @Param			data	body		system_schema.SystemAuthDeptAddReq	true	"新增参数"
// @Success		200		{object}	response.Response{data=string}		"成功"
// @Router			/api/admin/system/dept/add [post]
func (dh DeptHandler) Add(c *gin.Context) {
	addReq, errs := request.BindBody[system_schema.SystemAuthDeptAddReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	createId, err := system_service.DeptService.Add(addReq)
	response.SendJSON(c, createId, err)
}

// @Summary		部门编辑
// @Description	编辑部门
// @Tags			system_dept-部门
// @Param			token	header		string								true	"token"
// @Param			data	body		system_schema.SystemAuthDeptEditReq	true	"编辑参数"
// @Success		200		{object}	response.Response					"成功"
// @Router			/api/admin/system/dept/edit [post]
func (dh DeptHandler) Edit(c *gin.Context) {
	editReq, errs := request.BindBody[system_schema.SystemAuthDeptEditReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	err := system_service.DeptService.Edit(editReq)
	response.SendJSON(c, nil, err)
}

// @Summary		部门删除
// @Description	删除部门
// @Tags			system_dept-部门
// @Param			token	header		string				true	"token"
// @Param			id		body		string				true	"主键"
// @Success		200		{object}	response.Response	"成功"
// @Router			/api/admin/system/dept/del [post]
func (dh DeptHandler) Del(c *gin.Context) {
	delReq, errs := request.BindBody[system_schema.SystemAuthDeptDelReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	err := system_service.DeptService.Del(delReq.ID)
	response.SendJSON(c, nil, err)
}

// @Summary		部门拖拽排序
// @Description	同级部门拖拽排序，按传入 id 顺序持久化
// @Tags			system_dept-部门
// @Param			token	header		string				true	"token"
// @Param			ids		body		[]string			true	"部门id顺序"
// @Success		200		{object}	response.Response	"成功"
// @Router			/api/admin/system/dept/sort [post]
func (dh DeptHandler) Sort(c *gin.Context) {
	sortReq, errs := request.BindBody[system_schema.SystemAuthDeptSortReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	err := system_service.DeptService.Sort(sortReq.Ids)
	response.SendJSON(c, nil, err)
}
