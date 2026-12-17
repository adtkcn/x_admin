package generator_controller

import (
	"x_admin/app/schema/generator_schema"
	"x_admin/app/service/generator_service"
	"x_admin/core/request"
	"x_admin/core/response"

	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
)

// GenHandler 代码生成器控制器
type GenHandler struct{}

// @Summary		数据表列表
// @Description	获取数据库表列表
// @Tags			generator-代码生成器
// @Param			token			header		string																			true	"token"
// @Param			pageNo			query		int																				true	"页码"
// @Param			pageSize		query		int																				true	"每页数量"
// @Param			table_name		query		string																			false	"表名"
// @Param			table_comment	query		string																			false	"表描述"
// @Success		200				{object}	response.Response{data=response.PageResp{lists=generator_schema.DbTableResp}}	"成功"
// @Router			/api/admin/generator/dbTables [get]
func (gh GenHandler) DbTables(c *gin.Context) {
	page, errs := request.BindQuery[request.PageReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	tbReq, errs := request.BindQuery[generator_schema.DbTablesReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	lists, count, err := generator_service.GenerateService.DbTables(page, tbReq)
	response.SendJSON(c, response.Page(page.PageNo, page.PageSize, count, lists), err)
}

// @Summary		生成列表
// @Description	获取生成列表
// @Tags			generator-代码生成器
// @Param			token			header		string																			true	"token"
// @Param			pageNo			query		int																				true	"页码"
// @Param			pageSize		query		int																				true	"每页数量"
// @Param			table_name		query		string																			false	"表名"
// @Param			table_comment	query		string																			false	"表描述"
// @Param			start_time		query		time.Time																		false	"开始时间"
// @Param			end_time		query		time.Time																		false	"结束时间"
// @Success		200				{object}	response.Response{data=response.PageResp{lists=generator_schema.GenTableResp}}	"成功"
// @Router			/api/admin/generator/list [get]
func (gh GenHandler) List(c *gin.Context) {
	page, errs := request.BindQuery[request.PageReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	listReq, errs := request.BindQuery[generator_schema.ListTableReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	lists, count, err := generator_service.GenerateService.List(page, listReq)
	response.SendJSON(c, response.Page(page.PageNo, page.PageSize, count, lists), err)
}

// @Summary		生成详情
// @Description	获取生成详情
// @Tags			generator-代码生成器
// @Param			token	header		string													true	"token"
// @Param			id		query		string													true	"主键"
// @Success		200		{object}	response.Response{data=generator_schema.GenTableResp}	"成功"
// @Router			/api/admin/generator/detail [get]
func (gh GenHandler) Detail(c *gin.Context) {
	detailReq, errs := request.BindQuery[generator_schema.DetailTableReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	res, err := generator_service.GenerateService.Detail(detailReq.ID)
	response.SendJSON(c, res, err)
}

// @Summary		导入表结构
// @Description	导入数据库表结构
// @Tags			generator-代码生成器
// @Param			token	header		string				true	"token"
// @Param			tables	query		string				true	"表名列表(逗号分隔)"
// @Success		200		{object}	response.Response	"成功"
// @Router			/api/admin/generator/importTable [get]
func (gh GenHandler) ImportTable(c *gin.Context) {
	importReq, errs := request.BindQuery[generator_schema.ImportTableReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	err := generator_service.GenerateService.ImportTable(strings.Split(importReq.Tables, ","))
	response.SendJSON(c, nil, err)
}

// @Summary		同步表结构
// @Description	同步数据库表结构
// @Tags			generator-代码生成器
// @Param			token	header		string				true	"token"
// @Param			id		query		string				true	"主键"
// @Success		200		{object}	response.Response	"成功"
// @Router			/api/admin/generator/syncTable [get]
func (gh GenHandler) SyncTable(c *gin.Context) {
	syncReq, errs := request.BindQuery[generator_schema.SyncTableReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	err := generator_service.GenerateService.SyncTable(syncReq.ID)
	response.SendJSON(c, nil, err)
}

// @Summary		编辑表结构
// @Description	编辑表结构信息
// @Tags			generator-代码生成器
// @Param			token	header		string							true	"token"
// @Param			data	body		generator_schema.EditTableReq	true	"编辑参数"
// @Success		200		{object}	response.Response				"成功"
// @Router			/api/admin/generator/editTable [post]
func (gh GenHandler) EditTable(c *gin.Context) {
	editReq, errs := request.BindJSON[generator_schema.EditTableReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	err := generator_service.GenerateService.EditTable(editReq)
	response.SendJSON(c, nil, err)
}

// @Summary		删除表结构
// @Description	删除表结构
// @Tags			generator-代码生成器
// @Param			token	header		string				true	"token"
// @Param			ids		body		[]string			true	"主键列表"
// @Success		200		{object}	response.Response	"成功"
// @Router			/api/admin/generator/delTable [post]
func (gh GenHandler) DelTable(c *gin.Context) {
	delReq, errs := request.BindJSON[generator_schema.DelTableReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	err := generator_service.GenerateService.DelTable(delReq.Ids)
	response.SendJSON(c, nil, err)
}

// @Summary		预览代码
// @Description	预览生成的代码
// @Tags			generator-代码生成器
// @Param			token	header		string										true	"token"
// @Param			id		query		string										true	"主键"
// @Success		200		{object}	response.Response{data=map[string]string}	"成功"
// @Router			/api/admin/generator/previewCode [get]
func (gh GenHandler) PreviewCode(c *gin.Context) {
	previewReq, errs := request.BindQuery[generator_schema.PreviewCodeReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	res, err := generator_service.GenerateService.PreviewCode(previewReq.ID)
	response.SendJSON(c, res, err)
}

// @Summary		下载代码
// @Description	下载生成的代码
// @Tags			generator-代码生成器
// @Param			token	header	string	true	"token"
// @Param			tables	query	string	true	"表名列表(逗号分隔)"
// @Success		200		"文件流(zip格式)"
// @Router			/api/admin/generator/downloadCode [get]
func (gh GenHandler) DownloadCode(c *gin.Context) {
	downloadReq, errs := request.BindQuery[generator_schema.DownloadReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	zipBytes, err := generator_service.GenerateService.DownloadCode(strings.Split(downloadReq.Tables, ","))
	if response.IsFail(c, err) {
		return
	}
	contentType := "application/zip"
	c.Header("Content-Type", contentType)
	c.Header("Content-Disposition", "attachment; filename=gen-"+downloadReq.Tables+".zip")
	c.Data(http.StatusOK, contentType, zipBytes)
}
