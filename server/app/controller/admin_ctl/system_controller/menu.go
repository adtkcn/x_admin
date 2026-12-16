package system_controller

import (
	"x_admin/app/schema/system_schema"
	"x_admin/app/service/system_service"
	"x_admin/config"
	"x_admin/core/response"
	"x_admin/util"

	"github.com/gin-gonic/gin"
)

// MenuHandler 菜单控制器
type MenuHandler struct{}

// @Summary		菜单路由
// @Description	获取当前管理员的菜单路由
// @Tags			system_menu-菜单
// @Param			token	header		string														true	"token"
// @Success		200		{object}	response.Response{data=[]system_schema.SystemAuthMenuResp}	"成功"
// @Router			/api/admin/system/menu/route [get]
func (mh MenuHandler) Route(c *gin.Context) {
	adminId := config.AdminConfig.GetAdminId(c)

	res, err := system_service.MenuService.SelectMenuByAdminId(adminId)
	response.SendJSON(c, res, err)
}

// @Summary		菜单列表
// @Description	获取菜单列表
// @Tags			system_menu-菜单
// @Param			token	header		string														true	"token"
// @Success		200		{object}	response.Response{data=[]system_schema.SystemAuthMenuResp}	"成功"
// @Router			/api/admin/system/menu/list [get]
func (mh MenuHandler) List(c *gin.Context) {
	res, err := system_service.MenuService.List()
	response.SendJSON(c, res, err)
}

// @Summary		菜单详情
// @Description	获取菜单详情
// @Tags			system_menu-菜单
// @Param			token	header		string														true	"token"
// @Param			id		query		string														true	"主键"
// @Success		200		{object}	response.Response{data=system_schema.SystemAuthMenuResp}	"成功"
// @Router			/api/admin/system/menu/detail [get]
func (mh MenuHandler) Detail(c *gin.Context) {
	var detailReq system_schema.SystemAuthMenuDetailReq
	if response.IsFail(c, util.VerifyUtil.VerifyQuery(c, &detailReq)) {
		return
	}
	res, err := system_service.MenuService.Detail(detailReq.ID)
	response.SendJSON(c, res, err)
}

// @Summary		新增菜单
// @Description	新增菜单
// @Tags			system_menu-菜单
// @Param			token	header		string								true	"token"
// @Param			data	body		system_schema.SystemAuthMenuAddReq	true	"新增参数"
// @Success		200		{object}	response.Response{data=string}		"成功"
// @Router			/api/admin/system/menu/add [post]
func (mh MenuHandler) Add(c *gin.Context) {
	var addReq system_schema.SystemAuthMenuAddReq
	if response.IsFail(c, util.VerifyUtil.VerifyJSON(c, &addReq)) {
		return
	}
	createId, e := system_service.MenuService.Add(addReq)
	response.SendJSON(c, createId, e)
}

// @Summary		编辑菜单
// @Description	编辑菜单
// @Tags			system_menu-菜单
// @Param			token	header		string								true	"token"
// @Param			data	body		system_schema.SystemAuthMenuEditReq	true	"编辑参数"
// @Success		200		{object}	response.Response					"成功"
// @Router			/api/admin/system/menu/edit [post]
func (mh MenuHandler) Edit(c *gin.Context) {
	var editReq system_schema.SystemAuthMenuEditReq
	if response.IsFail(c, util.VerifyUtil.VerifyJSON(c, &editReq)) {
		return
	}
	response.SendJSON(c, nil, system_service.MenuService.Edit(editReq))
}

// @Summary		删除菜单
// @Description	删除菜单
// @Tags			system_menu-菜单
// @Param			token	header		string				true	"token"
// @Param			id		body		string				true	"主键"
// @Success		200		{object}	response.Response	"成功"
// @Router			/api/admin/system/menu/del [post]
func (mh MenuHandler) Del(c *gin.Context) {
	var delReq system_schema.SystemAuthMenuDelReq
	if response.IsFail(c, util.VerifyUtil.VerifyJSON(c, &delReq)) {
		return
	}
	response.SendJSON(c, nil, system_service.MenuService.Del(delReq.ID))
}

// @Summary		菜单拖拽排序
// @Description	同级菜单拖拽排序，按传入 id 顺序持久化
// @Tags			system_menu-菜单
// @Param			token	header		string				true	"token"
// @Param			ids		body		[]string			true	"菜单id顺序"
// @Success		200		{object}	response.Response	"成功"
// @Router			/api/admin/system/menu/sort [post]
func (mh MenuHandler) Sort(c *gin.Context) {
	var sortReq system_schema.SystemAuthMenuSortReq
	if response.IsFail(c, util.VerifyUtil.VerifyBody(c, &sortReq)) {
		return
	}
	err := system_service.MenuService.Sort(sortReq.Ids)
	response.SendJSON(c, nil, err)
}
