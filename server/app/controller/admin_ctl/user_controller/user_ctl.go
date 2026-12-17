package user_controller

import (
	"x_admin/app/schema/user_schema"
	"x_admin/app/service/user_service"
	"x_admin/core/request"
	"x_admin/core/response"
	"x_admin/util"

	"github.com/gin-gonic/gin"
)

type UserHandler struct{}

// @Summary	用户列表
// @Tags		user-用户
// @Router		/api/admin/user/list [get]
func (hd *UserHandler) List(c *gin.Context) {
	var page request.PageReq
	var listReq user_schema.UserListReq
	if response.IsFail(c, util.VerifyUtil.VerifyQuery(c, &page)) {
		return
	}
	if response.IsFail(c, util.VerifyUtil.VerifyQuery(c, &listReq)) {
		return
	}
	lists, count, err := user_service.UserService.List(page, listReq)
	response.SendJSON(c, response.Page(page.PageNo, page.PageSize, count, lists), err)
}

// @Summary	用户详情
// @Router		/api/admin/user/detail [get]
func (hd *UserHandler) Detail(c *gin.Context) {
	var detailReq user_schema.UserPrimarykey
	if response.IsFail(c, util.VerifyUtil.VerifyQuery(c, &detailReq)) {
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
	var editReq user_schema.UserEditReq
	if response.IsFail(c, util.VerifyUtil.VerifyJSON(c, &editReq)) {
		return
	}
	err := user_service.UserService.Edit(editReq)
	response.SendJSON(c, editReq.Id, err)
}

// @Summary	用户禁用/启用
// @Router		/api/admin/user/disable [post]
func (hd *UserHandler) Disable(c *gin.Context) {
	var req user_schema.UserDisableReq
	if response.IsFail(c, util.VerifyUtil.VerifyJSON(c, &req)) {
		return
	}
	err := user_service.UserService.Disable(req)
	response.SendJSON(c, nil, err)
}

// @Summary	用户踢下线
// @Router		/api/admin/user/kick [post]
func (hd *UserHandler) Kick(c *gin.Context) {
	var req user_schema.UserPrimarykey
	if response.IsFail(c, util.VerifyUtil.VerifyJSON(c, &req)) {
		return
	}
	err := user_service.UserService.Kick(req.Id)
	response.SendJSON(c, nil, err)
}
