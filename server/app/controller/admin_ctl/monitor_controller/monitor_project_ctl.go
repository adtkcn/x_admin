package monitor_controller

import (
	"errors"
	"strings"
	"time"
	. "x_admin/app/schema/monitor_schema"
	"x_admin/app/service/monitor_service"
	"x_admin/core/request"
	"x_admin/core/response"
	"x_admin/util/excel_util"

	"github.com/gin-gonic/gin"
	"golang.org/x/sync/singleflight"
)

type MonitorProjectHandler struct {
	requestGroup singleflight.Group
}

// @Summary	监控项目列表
// @Tags		monitor_project-监控项目
// @Produce	json
// @Param		token				header		string																	true	"token"
// @Param		page_no				query		int																		true	"页码"
// @Param		page_size			query		int																		true	"每页数量"
// @Param		project_key			query		string																	false	"项目uuid"
// @Param		project_name		query		string																	false	"项目名称"
// @Param		project_type		query		string																	false	"项目类型go java web node php 等"
// @Param		status				query		number																	false	"是否启用: 0=否, 1=是"
// @Param		create_time_start	query		string																	false	"开始创建时间"
// @Param		create_time_end		query		string																	false	"结束创建时间"
// @Param		update_time_start	query		string																	false	"开始更新时间"
// @Param		update_time_end		query		string																	false	"结束更新时间"
// @Success	200					{object}	response.Response{ data=response.PageResp{ lists=[]MonitorProjectResp}}	"成功"
// @Router		/api/admin/monitor_project/list [get]
func (hd *MonitorProjectHandler) List(c *gin.Context) {
	page, errs := request.BindQuery[request.PageReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	listReq, errs := request.BindQuery[MonitorProjectListReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	lists, count, err := monitor_service.MonitorProjectService.List(page, listReq)
	response.SendJSON(c, response.Page(page.PageNo, page.PageSize, count, lists), err)
}

// @Summary	监控项目列表-所有
// @Tags		monitor_project-监控项目
// @Produce	json
// @Param		project_key			query		string											false	"项目uuid"
// @Param		project_name		query		string											false	"项目名称"
// @Param		project_type		query		string											false	"项目类型go java web node php 等"
// @Param		status				query		number											false	"是否启用: 0=否, 1=是"
// @Param		create_time_start	query		string											false	"开始创建时间"
// @Param		create_time_end		query		string											false	"结束创建时间"
// @Param		update_time_start	query		string											false	"开始更新时间"
// @Param		update_time_end		query		string											false	"结束更新时间"
// @Success	200					{object}	response.Response{ data=[]MonitorProjectResp}	"成功"
// @Router		/api/admin/monitor_project/list_all [get]
func (hd *MonitorProjectHandler) ListAll(c *gin.Context) {
	listReq, errs := request.BindQuery[MonitorProjectListReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	res, err := monitor_service.MonitorProjectService.ListAll(listReq)
	response.SendJSON(c, res, err)
}

// @Summary	监控项目详情
// @Tags		monitor_project-监控项目
// @Produce	json
// @Param		token	header		string										true	"token"
// @Param		id		query		string										false	"项目id"
// @Success	200		{object}	response.Response{ data=MonitorProjectResp}	"成功"
// @Router		/api/admin/monitor_project/detail [get]
func (hd *MonitorProjectHandler) Detail(c *gin.Context) {
	detailReq, errs := request.BindQuery[MonitorProjectDetailReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	res, err, _ := hd.requestGroup.Do("MonitorProject:Detail:"+detailReq.Id, func() (any, error) {
		v, err := monitor_service.MonitorProjectService.Detail(detailReq.Id)
		return v, err
	})

	response.SendJSON(c, res, err)
}

// @Summary	监控项目新增
// @Tags		monitor_project-监控项目
// @Produce	json
// @Param		token	header		string							true	"token"
// @Param		data	body		MonitorProjectAddReq			true	"新增参数"
// @Success	200		{object}	response.Response{data=string}	"成功"
// @Router		/api/admin/monitor_project/add [post]
func (hd *MonitorProjectHandler) Add(c *gin.Context) {
	addReq, errs := request.BindJSON[MonitorProjectAddReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	createId, e := monitor_service.MonitorProjectService.Add(addReq)
	response.SendJSON(c, createId, e)
}

// @Summary	监控项目编辑
// @Tags		monitor_project-监控项目
// @Produce	json
// @Param		token	header		string					true	"token"
// @Param		data	body		MonitorProjectEditReq	true	"编辑参数"
// @Success	200		{object}	response.Response		"成功"
// @Router		/api/admin/monitor_project/edit [post]
func (hd *MonitorProjectHandler) Edit(c *gin.Context) {
	editReq, errs := request.BindJSON[MonitorProjectEditReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, editReq.Id, monitor_service.MonitorProjectService.Edit(editReq))
}

// @Summary	监控项目删除
// @Tags		monitor_project-监控项目
// @Produce	json
// @Param		token	header		string				true	"token"
// @Param		id		body		string				true	"项目id"
// @Success	200		{object}	response.Response	"成功"
// @Router		/api/admin/monitor_project/del [post]
func (hd *MonitorProjectHandler) Del(c *gin.Context) {
	delReq, errs := request.BindJSON[MonitorProjectDelReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	response.SendJSON(c, nil, monitor_service.MonitorProjectService.Del(delReq.Id))
}

// @Summary	监控项目删除-批量
// @Tags		monitor_project-监控项目
//
// @Produce	json
// @Param		token	header		string				true	"token"
// @Param		ids		body		string				false	"逗号分割的id"
// @Success	200		{object}	response.Response	"成功"
// @Router		/api/admin/monitor_project/del_batch [post]
func (hd *MonitorProjectHandler) DelBatch(c *gin.Context) {
	delReq, errs := request.BindJSON[MonitorProjectDelBatchReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	if delReq.Ids == "" {
		response.SendFail(c, errors.New("请选择要删除的数据"))
		return
	}
	var Ids = strings.Split(delReq.Ids, ",")

	response.SendJSON(c, nil, monitor_service.MonitorProjectService.DelBatch(Ids))
}

// @Summary	监控项目导出
// @Tags		monitor_project-监控项目
// @Produce	json
// @Param		token				header	string	true	"token"
// @Param		project_key			query	string	false	"项目uuid"
// @Param		project_name		query	string	false	"项目名称"
// @Param		project_type		query	string	false	"项目类型go java web node php 等"
// @Param		status				query	number	false	"是否启用: 0=否, 1=是"
// @Param		create_time_start	query	string	false	"开始创建时间"
// @Param		create_time_end		query	string	false	"结束创建时间"
// @Param		update_time_start	query	string	false	"开始更新时间"
// @Param		update_time_end		query	string	false	"结束更新时间"
// @Router		/api/admin/monitor_project/export_file [get]
func (hd *MonitorProjectHandler) ExportFile(c *gin.Context) {
	listReq, errs := request.BindQuery[MonitorProjectListReq](c)
	if response.IsBindFail(c, errs) {
		return
	}
	res, err := monitor_service.MonitorProjectService.ExportFile(listReq)
	if err != nil {
		response.SendFail(c, response.CheckErr(err, "查询信息失败"))
		return
	}
	f, err := excel_util.Export(res, monitor_service.MonitorProjectService.GetExcelCol(), "Sheet1", "监控项目")
	if err != nil {
		response.SendFail(c, response.CheckErr(err, "导出失败"))
		return
	}
	excel_util.DownLoadExcel("监控项目"+time.Now().Format("20060102-150405"), c.Writer, f)
}

// @Summary	监控项目导入
// @Tags		monitor_project-监控项目
// @Produce	json
// @Router		/api/admin/monitor_project/import_file [post]
func (hd *MonitorProjectHandler) ImportFile(c *gin.Context) {
	file, _, err := c.Request.FormFile("file")
	if err != nil {
		response.SendFail(c, response.CheckErr(err, "文件不存在"))
		return
	}
	defer file.Close()
	importList := []MonitorProjectResp{}
	err = excel_util.GetExcelData(file, &importList, monitor_service.MonitorProjectService.GetExcelCol())
	if err != nil {
		response.SendFail(c, response.CheckErr(err, "文件解析失败"))
		return
	}

	err = monitor_service.MonitorProjectService.ImportFile(importList)
	response.SendJSON(c, nil, err)
}
