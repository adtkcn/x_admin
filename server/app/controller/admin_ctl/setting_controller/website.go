package setting_controller

import (
	"github.com/gin-gonic/gin"
	"x_admin/app/schema/setting_schema"
	"x_admin/app/service/setting_service"
	"x_admin/core/request"
	"x_admin/core/response"
)

// WebsiteHandler 网站设置控制器
type WebsiteHandler struct{}

// @Summary		获取网站信息
// @Description	获取网站设置信息
// @Tags			setting_website-网站设置
// @Param			token	header		string										true	"token"
// @Success		200		{object}	response.Response{data=map[string]string}	"成功"
// @Router			/api/admin/setting/website/detail [get]
func (wh WebsiteHandler) Detail(c *gin.Context) {
	res, err := setting_service.WebsiteService.Detail()
	response.SendJSON(c, res, err)
}

// @Summary		保存网站信息
// @Description	保存网站设置信息
// @Tags			setting_website-网站设置
// @Param			token		header		string				true	"token"
// @Param			name		body		string				false	"网站名称"
// @Param			logo		body		string				false	"网站图标"
// @Param			favicon		body		string				false	"网站LOGO"
// @Param			backdrop	body		string				false	"登录页广告图"
// @Success		200			{object}	response.Response	"成功"
// @Router			/api/admin/setting/website/save [post]
func (wh WebsiteHandler) Save(c *gin.Context) {
	wsReq, errs := request.BindJSON[setting_schema.SettingWebsiteReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, setting_service.WebsiteService.Save(wsReq))
}
