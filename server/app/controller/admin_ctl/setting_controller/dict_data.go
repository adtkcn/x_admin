package setting_controller

import (
	"github.com/gin-gonic/gin"
	"x_admin/app/schema/setting_schema"
	"x_admin/app/service/setting_service"
	"x_admin/core/request"
	"x_admin/core/response"
)

// DictDataHandler 字典数据控制器
type DictDataHandler struct{}

// @Summary		字典数据所有
// @Description	获取字典数据列表(不分页)
// @Tags			setting_dictData-字典数据
// @Param			token		header		string															true	"token"
// @Param			dict_type	query		string															false	"字典类型"
// @Param			name		query		string															false	"键"
// @Param			value		query		string															false	"值"
// @Param			status		query		int8															false	"状态: 0=停用,1=启用"
// @Success		200			{object}	response.Response{data=[]setting_schema.SettingDictDataResp}	"成功"
// @Router			/api/admin/setting/dictData/all [get]
func (ddh DictDataHandler) All(c *gin.Context) {
	allReq, errs := request.BindQuery[setting_schema.SettingDictDataListReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	res, err := setting_service.DictDataService.All(allReq)
	response.SendJSON(c, res, err)
}

// @Summary		字典数据详情
// @Description	获取字典数据详情
// @Tags			setting_dictData-字典数据
// @Param			token	header		string														true	"token"
// @Param			id		query		string														true	"主键"
// @Success		200		{object}	response.Response{data=setting_schema.SettingDictDataResp}	"成功"
// @Router			/api/admin/setting/dictData/detail [get]
func (ddh DictDataHandler) Detail(c *gin.Context) {
	detailReq, errs := request.BindQuery[setting_schema.SettingDictDataDetailReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	res, err := setting_service.DictDataService.Detail(detailReq.ID)
	response.SendJSON(c, res, err)
}

// @Summary		字典数据新增
// @Description	新增字典数据
// @Tags			setting_dictData-字典数据
// @Param			token	header		string									true	"token"
// @Param			data	body		setting_schema.SettingDictDataAddReq	true	"新增参数"
// @Success		200		{object}	response.Response{data=string}			"成功"
// @Router			/api/admin/setting/dictData/add [post]
func (ddh DictDataHandler) Add(c *gin.Context) {
	addReq, errs := request.BindJSON[setting_schema.SettingDictDataAddReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	createId, e := setting_service.DictDataService.Add(addReq)
	response.SendJSON(c, createId, e)
}

// @Summary		字典数据编辑
// @Description	编辑字典数据
// @Tags			setting_dictData-字典数据
// @Param			token	header		string									true	"token"
// @Param			data	body		setting_schema.SettingDictDataEditReq	true	"编辑参数"
// @Success		200		{object}	response.Response						"成功"
// @Router			/api/admin/setting/dictData/edit [post]
func (ddh DictDataHandler) Edit(c *gin.Context) {
	editReq, errs := request.BindJSON[setting_schema.SettingDictDataEditReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, setting_service.DictDataService.Edit(editReq))
}

// @Summary		字典数据删除
// @Description	删除字典数据
// @Tags			setting_dictData-字典数据
// @Param			token	header		string				true	"token"
// @Param			ids		body		[]string			true	"主键列表"
// @Success		200		{object}	response.Response	"成功"
// @Router			/api/admin/setting/dictData/del [post]
func (ddh DictDataHandler) Del(c *gin.Context) {
	delReq, errs := request.BindJSON[setting_schema.SettingDictDataDelReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, setting_service.DictDataService.Del(delReq))
}
