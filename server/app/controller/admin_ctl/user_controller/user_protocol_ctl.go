package user_controller

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"x_admin/app/schema/user_schema"
	"x_admin/app/service/user_service"
	"x_admin/config"
	"x_admin/core/request"
	"x_admin/core/response"
	"x_admin/util/excel_util"

	"github.com/gin-gonic/gin"
	"golang.org/x/sync/singleflight"
)

type UserProtocolHandler struct {
	// 防止缓存击穿场景，将大量重复数据库查询合并为一次。
	requestGroup singleflight.Group
}

// @Summary	用户协议列表
// @Tags		user_protocol-用户协议
// @Produce	json
// @Param		token				header		string																			true	"token"
// @Param		pageNo				query		int																				true	"页码"
// @Param		pageSize			query		int																				true	"每页数量"
// @Param		title				query		string																			false	"标题"
// @Param		content				query		string																			false	"协议内容"
// @Param		version				query		number																			false	"版本"
// @Param		create_time_start	query		string																			false	"创建时间"
// @Param		create_time_end		query		string																			false	"创建时间"
// @Param		update_time_start	query		string																			false	"更新时间"
// @Param		update_time_end		query		string																			false	"更新时间"
//
// @Success	200					{object}	response.Response{data=response.PageResp{lists=[]user_schema.UserProtocolResp}}	"成功"
// @Router		/api/admin/user_protocol/list [get]
func (hd *UserProtocolHandler) List(c *gin.Context) {
	page, errs := request.BindQuery[request.PageReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	listReq, errs := request.BindQuery[user_schema.UserProtocolListReq](c)
	if response.IsBindFail(c, errs) {
		return
	}

	lists, count, err := user_service.UserProtocolService.List(page, listReq)
	response.SendJSON(c, response.Page(page.PageNo, page.PageSize, count, lists), err)
}

// @Summary	用户协议列表-所有
// @Tags		user_protocol-用户协议
// @Produce	json
// @Param		token				header		string													true	"token"
// @Param		title				query		string													false	"标题"
// @Param		content				query		string													false	"协议内容"
// @Param		version				query		number													false	"版本"
// @Param		create_time_start	query		string													false	"创建时间"
// @Param		create_time_end		query		string													false	"创建时间"
// @Param		update_time_start	query		string													false	"更新时间"
// @Param		update_time_end		query		string													false	"更新时间"
// @Success	200					{object}	response.Response{data=[]user_schema.UserProtocolResp}	"成功"
// @Router		/api/admin/user_protocol/list_all [get]
func (hd *UserProtocolHandler) ListAll(c *gin.Context) {
	listReq, errs := request.BindQuery[user_schema.UserProtocolListReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	res, err := user_service.UserProtocolService.ListAll(listReq)
	response.SendJSON(c, res, err)
}

// @Summary	用户协议详情
// @Tags		user_protocol-用户协议
// @Produce	json
// @Param		token	header		string													true	"token"
// @Param		id		query		string													false	"id"
// @Success	200		{object}	response.Response{data=user_schema.UserProtocolResp}	"成功"
// @Router		/api/admin/user_protocol/detail [get]
func (hd *UserProtocolHandler) Detail(c *gin.Context) {
	detailReq, errs := request.BindQuery[user_schema.UserProtocolPrimarykey](c)
	if response.IsBindFail(c, errs) {
		return
	}
	res, err, _ := hd.requestGroup.Do(fmt.Sprintf("UserProtocol:Detail:%v", detailReq.Id), func() (any, error) {
		v, err := user_service.UserProtocolService.Detail(detailReq.Id)
		return v, err
	})

	response.SendJSON(c, res, err)
}

// @Summary	用户协议新增
// @Tags		user_protocol-用户协议
// @Produce	json
// @Param		token	header		string							true	"token"
// @Param		data	body		user_schema.UserProtocolAddReq	true	"新增参数"
// @Success	200		{object}	response.Response{data=string}	"成功"
// @Router		/api/admin/user_protocol/add [post]
func (hd *UserProtocolHandler) Add(c *gin.Context) {
	addReq, errs := request.BindJSON[user_schema.UserProtocolAddReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	// 添加创建人
	var adminId = config.AdminConfig.GetAdminId(c)

	createId, err := user_service.UserProtocolService.Add(addReq, adminId)
	response.SendJSON(c, createId, err)
}

// @Summary	用户协议编辑
// @Tags		user_protocol-用户协议
// @Produce	json
// @Param		token	header		string							true	"token"
// @Param		data	body		user_schema.UserProtocolEditReq	true	"编辑参数"
// @Success	200		{object}	response.Response				"成功"
// @Router		/api/admin/user_protocol/edit [post]
func (hd *UserProtocolHandler) Edit(c *gin.Context) {
	editReq, errs := request.BindJSON[user_schema.UserProtocolEditReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	err := user_service.UserProtocolService.Edit(editReq)
	response.SendJSON(c, editReq.Id, err)
}

// @Summary	用户协议删除
// @Tags		user_protocol-用户协议
// @Produce	json
// @Param		token	header		string				true	"token"
// @Param		id		body		string				false	"id"
// @Success	200		{object}	response.Response	"成功"
// @Router		/api/admin/user_protocol/del [post]
func (hd *UserProtocolHandler) Del(c *gin.Context) {
	delReq, errs := request.BindJSON[user_schema.UserProtocolPrimarykey](c)
	if response.IsBindFail(c, errs) {
		return
	}
	err := user_service.UserProtocolService.Del(delReq.Id)
	response.SendJSON(c, nil, err)
}

// @Summary	用户协议删除-批量
// @Tags		user_protocol-用户协议
//
// @Produce	json
// @Param		token	header		string				true	"token"
// @Param		ids		body		string				false	"逗号分割的id"
// @Success	200		{object}	response.Response	"成功"
// @Router		/api/admin/user_protocol/del_batch [post]
func (hd *UserProtocolHandler) DelBatch(c *gin.Context) {
	delReq, errs := request.BindJSON[user_schema.UserProtocolDelBatchReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	if delReq.Ids == "" {
		response.SendFail(c, errors.New("请选择要删除的数据"))
		return
	}
	var Ids = strings.Split(delReq.Ids, ",")

	err := user_service.UserProtocolService.DelBatch(Ids)
	response.SendJSON(c, nil, err)
}

// @Summary	用户协议导出
// @Tags		user_protocol-用户协议
// @Produce	json
// @Param		token				header		string				true	"token"
// @Param		title				query		string				false	"标题"
// @Param		content				query		string				false	"协议内容"
// @Param		version				query		number				false	"版本"
// @Param		create_time_start	query		string				false	"创建时间"
// @Param		create_time_end		query		string				false	"创建时间"
// @Param		update_time_start	query		string				false	"更新时间"
// @Param		update_time_end		query		string				false	"更新时间"
// @Success	200					{file}		string				"成功"
// @Failure	500					{object}	response.Response	"失败"
// @Router		/api/admin/user_protocol/export_file [get]
func (hd *UserProtocolHandler) ExportFile(c *gin.Context) {
	listReq, errs := request.BindQuery[user_schema.UserProtocolListReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	res, err := user_service.UserProtocolService.ExportFile(listReq)
	if err != nil {
		response.SendFail(c, response.CheckErr(err, "查询信息失败"))
		return
	}
	f, err := excel_util.Export(res, user_service.UserProtocolService.GetExcelCol(), "Sheet1", "用户协议")
	if err != nil {
		response.SendFail(c, response.CheckErr(err, "导出失败"))
		return
	}
	excel_util.DownLoadExcel("用户协议"+time.Now().Format("20060102-150405"), c.Writer, f)
}

// @Summary	用户协议导入
// @Tags		user_protocol-用户协议
// @Produce	json
// @Param		token	header		string				true	"token"
// @Param		file	formData	file				true	"导入文件"
// @Success	200		{object}	response.Response	"成功"
// @Router		/api/admin/user_protocol/import_file [post]
func (hd *UserProtocolHandler) ImportFile(c *gin.Context) {
	file, _, err := c.Request.FormFile("file")
	if err != nil {
		response.SendFail(c, response.CheckErr(err, "文件不存在"))
		return
	}
	defer file.Close()
	importList := []user_schema.UserProtocolResp{}
	err = excel_util.GetExcelData(file, &importList, user_service.UserProtocolService.GetExcelCol())
	if err != nil {
		response.SendFail(c, response.CheckErr(err, "文件解析失败"))
		return
	}

	err = user_service.UserProtocolService.ImportFile(importList)
	response.SendJSON(c, nil, err)
}
