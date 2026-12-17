package user_controller

import (
	"github.com/gin-gonic/gin"
	"x_admin/app/schema/user_schema"
	"x_admin/app/service/user_service"
	"x_admin/core/request"
	"x_admin/core/response"
)

type UserHandler struct{}

// @Summary	用户列表
// @Tags		user-用户
// @Router		/api/admin/user/list [get]
func (hd *UserHandler) List(c *gin.Context) {
	page, errs := request.BindQuery[request.PageReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	listReq, errs := request.BindQuery[user_schema.UserListReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	lists, count, err := user_service.UserService.List(page, listReq)
	response.SendJSON(c, response.Page(page.PageNo, page.PageSize, count, lists), err)
}

// @Summary	用户详情
// @Router		/api/admin/user/detail [get]
func (hd *UserHandler) Detail(c *gin.Context) {
	detailReq, errs := request.BindQuery[user_schema.UserPrimarykey](c)
	if response.IsBindFail(c, errs) {
		return
	}
	res, err := user_service.UserService.Detail(detailReq.Id)
	response.SendJSON(c, res, err)
}

// @Summary	用户编辑
// @Tags		user-用户
// @Produce	json
// @Param		token	header		string					true	"token"
// @Param		data	body		user_schema.UserEditReq	true	"编辑参数"
// @Success	200		{object}	response.Response		"成功"
// @Router		/api/admin/user/edit [post]
func (hd *UserHandler) Edit(c *gin.Context) {
	editReq, errs := request.BindJSON[user_schema.UserEditReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	err := user_service.UserService.Edit(editReq)
	response.SendJSON(c, editReq.Id, err)
}

// @Summary	用户禁用/启用
// @Router		/api/admin/user/disable [post]
func (hd *UserHandler) Disable(c *gin.Context) {
	req, errs := request.BindJSON[user_schema.UserDisableReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	err := user_service.UserService.Disable(req)
	response.SendJSON(c, nil, err)
}

// @Summary	用户踢下线
// @Router		/api/admin/user/kick [post]
func (hd *UserHandler) Kick(c *gin.Context) {
	req, errs := request.BindJSON[user_schema.UserPrimarykey](c)
	if response.IsBindFail(c, errs) {
		return
	}
	err := user_service.UserService.Kick(req.Id)
	response.SendJSON(c, nil, err)
}
