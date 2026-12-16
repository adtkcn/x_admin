package flow_service

import (
	"errors"

	"x_admin/app/model/flow_model"
	"x_admin/app/schema/flow_schema"
	"x_admin/core"
	"x_admin/core/request"
	"x_admin/core/response"
	"x_admin/util"
	"x_admin/util/convert_util"

	"gorm.io/gorm"
)

var ApplyService = NewFlowApplyService()

// NewFlowApplyService 初始化
func NewFlowApplyService() *flowApplyService {
	db := core.GetDB()
	return &flowApplyService{db: db}
}

// flowApplyService 申请流程服务实现类
type flowApplyService struct {
	db *gorm.DB
}

// List 申请流程列表
func (service flowApplyService) List(page request.PageReq, listReq flow_schema.FlowApplyListReq) (res response.PageResp, e error) {
	// 分页信息
	limit := page.PageSize
	offset := page.PageSize * (page.PageNo - 1)
	// 查询
	dbModel := service.db.Model(&flow_model.FlowApply{})
	if listReq.TemplateId != "" {
		dbModel = dbModel.Where("template_id = ?", listReq.TemplateId)
	}
	if listReq.ApplyUserId != "" {
		dbModel = dbModel.Where("apply_user_id = ?", listReq.ApplyUserId)
	}
	if listReq.ApplyUserNickname != "" {
		dbModel = dbModel.Where("apply_user_nickname like ?", "%"+listReq.ApplyUserNickname+"%")
	}
	if listReq.FlowName != "" {
		dbModel = dbModel.Where("flow_name like ?", "%"+listReq.FlowName+"%")
	}
	if listReq.FlowGroup > 0 {
		dbModel = dbModel.Where("flow_group = ?", listReq.FlowGroup)
	}
	if listReq.FlowRemark != "" {
		dbModel = dbModel.Where("flow_remark = ?", listReq.FlowRemark)
	}
	if listReq.FlowFormData != "" {
		dbModel = dbModel.Where("flow_form_data = ?", listReq.FlowFormData)
	}
	if listReq.FlowProcessData != "" {
		dbModel = dbModel.Where("flow_process_data = ?", listReq.FlowProcessData)
	}
	if listReq.Status > 0 {
		dbModel = dbModel.Where("status = ?", listReq.Status)
	}
	// 总数
	var count int64
	err := dbModel.Count(&count).Error
	if e = response.CheckErr(err, "列表总数获取失败"); e != nil {
		return
	}
	// 数据
	var modelList []flow_model.FlowApply
	err = dbModel.Limit(limit).Offset(offset).Order("id desc").Find(&modelList).Error
	if e = response.CheckErr(err, "列表获取失败"); e != nil {
		return
	}
	result := []flow_schema.FlowApplyResp{}
	convert_util.Copy(&result, modelList)
	return response.PageResp{
		PageNo:   page.PageNo,
		PageSize: page.PageSize,
		Count:    count,
		Lists:    result,
	}, nil
}

// GetTodoCount 待办审批数量：全局处于“审批中”(status=2) 的流程数
func (service flowApplyService) GetTodoCount() (int64, error) {
	var count int64
	err := service.db.Model(&flow_model.FlowApply{}).Where("status = ?", 2).Count(&count).Error
	return count, response.CheckErr(err, "统计待办审批失败")
}

// Detail 申请流程详情
func (service flowApplyService) Detail(id string) (res flow_schema.FlowApplyResp, e error) {
	var obj flow_model.FlowApply
	err := service.db.Where("id = ?", id).First(&obj).Error
	if e = response.CheckDBErr(err, "数据不存在!", "详情获取失败"); e != nil {
		return
	}
	convert_util.Copy(&res, obj)
	return
}

// Add 申请流程新增
func (service flowApplyService) Add(addReq flow_schema.FlowApplyAddReq) (createId string, e error) {
	var obj flow_model.FlowApply
	flow_template_resp, err := TemplateService.Detail(addReq.TemplateId)
	// Detail 内部已包装语义化业务错误，此处直接透传，不做二次包装
	if err != nil {
		return "", err
	}
	convert_util.Copy(&obj, addReq)
	// obj.FlowName = flow_template_resp.FlowName
	obj.FlowGroup = flow_template_resp.FlowGroup
	obj.FlowRemark = flow_template_resp.FlowRemark
	obj.FlowFormData = flow_template_resp.FlowFormData
	obj.FlowProcessData = flow_template_resp.FlowProcessData
	obj.FlowProcessDataList = flow_template_resp.FlowProcessDataList

	err = service.db.Create(&obj).Error
	e = response.CheckErr(err, "添加失败")
	if e != nil {
		return
	}
	createId = obj.Id
	return
}

// Edit 申请流程编辑
func (service flowApplyService) Edit(editReq flow_schema.FlowApplyEditReq) (e error) {
	var obj flow_model.FlowApply
	err := service.db.Where("id = ?", editReq.Id).First(&obj).Error
	// 校验
	if e = response.CheckDBErr(err, "数据不存在!", "待编辑数据查找失败"); e != nil {
		return
	}
	// 更新
	convert_util.Copy(&obj, editReq)
	err = service.db.Model(&obj).Updates(obj).Error
	e = response.CheckErr(err, "编辑失败")
	return
}

// Del 申请流程删除
func (service flowApplyService) Del(id string) (e error) {
	var obj flow_model.FlowApply
	err := service.db.Where("id = ?", id).First(&obj).Error
	// 校验
	if e = response.CheckDBErr(err, "数据不存在!", "待删除数据查找失败"); e != nil {
		return
	}
	if obj.Status == 2 {
		// 审批中不允许删除
		e = errors.New("审批中不允许删除")
		return
	}
	// 删除
	obj.IsDelete = 1
	obj.DeleteTime = util.NullTimeUtil.Now()
	err = service.db.Save(&obj).Error
	e = response.CheckErr(err, "Del Save err")
	return
}
