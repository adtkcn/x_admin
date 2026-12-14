package cron_service

import (
	"x_admin/app/model/system_model"
	"x_admin/app/schema/system_schema"
	"x_admin/core"
	"x_admin/core/request"
	"x_admin/core/response"
	"x_admin/util"
	"x_admin/util/convert_util"
	"x_admin/util/excel_util"

	"github.com/adtkcn/x_null"
	"gorm.io/gorm"
)

// BusEvtTaskChanged 定时任务变更事件：增删改后广播，cron 包订阅后即时重载动态任务。
const BusEvtTaskChanged = "cron.task.changed"

// emitTaskChanged 广播任务变更；Emit 未初始化时静默（如单测环境）。
func emitTaskChanged(id string) {
	if core.Emit == nil {
		return
	}
	if err := core.Emit.Emit(BusEvtTaskChanged, []byte(id)); err != nil {
		core.Logger.Errorf("[cron-bus] 广播任务变更失败 id=%s err=%v", id, err)
	}
}

var SystemCornService = NewSystemCornService()

// NewSystemCornService 初始化
func NewSystemCornService() *systemCornService {
	return &systemCornService{
		db: core.GetDB(),
		CacheUtil: util.CacheUtil{
			Name: "systemCorn",
		},
	}
}

// systemCornService 定时任务服务实现类
type systemCornService struct {
	db        *gorm.DB
	CacheUtil util.CacheUtil
}

// List 定时任务列表
func (service systemCornService) GetModel(listReq system_schema.SystemCornListReq) *gorm.DB {
	// 查询
	tableName := core.DBTableName(&system_model.SystemCorn{})

	dbModel := service.db.Model(&system_model.SystemCorn{}).Table(tableName + " as a").Joins("CreatedByUser")

	if listReq.TaskName.IsExistsAndNotNull() {
		dbModel = dbModel.Where("a.task_name like ?", "%"+listReq.TaskName.ValueOrZero()+"%")
	}

	if listReq.TaskCode.IsExistsAndNotNull() {
		dbModel = dbModel.Where("a.task_code = ?", listReq.TaskCode.ValueOrZero())
	}
	if listReq.CornExpr.IsExistsAndNotNull() {
		dbModel = dbModel.Where("a.corn_expr = ?", listReq.CornExpr.ValueOrZero())
	}
	if listReq.Status.IsExistsAndNotNull() {
		dbModel = dbModel.Where("a.Status = ?", listReq.Status.ValueOrZero())
	}
	if listReq.CreatedBy.IsExistsAndNotNull() {
		dbModel = dbModel.Where("a.created_by = ?", listReq.CreatedBy.ValueOrZero())
	}
	if listReq.Nickname.IsExistsAndNotNull() {
		dbModel = dbModel.Where("CreatedByUser.nickname like ?", "%"+listReq.Nickname.ValueOrZero()+"%")
	}

	if listReq.CreateTimeStart.IsExistsAndNotNull() {
		dbModel = dbModel.Where("a.create_time >= ?", listReq.CreateTimeStart.ValueOrZero())
	}
	if listReq.CreateTimeEnd.IsExistsAndNotNull() {
		dbModel = dbModel.Where("a.create_time <= ?", listReq.CreateTimeEnd.ValueOrZero())
	}
	if listReq.UpdateTimeStart.IsExistsAndNotNull() {
		dbModel = dbModel.Where("a.update_time >= ?", listReq.UpdateTimeStart.ValueOrZero())
	}
	if listReq.UpdateTimeEnd.IsExistsAndNotNull() {
		dbModel = dbModel.Where("a.update_time <= ?", listReq.UpdateTimeEnd.ValueOrZero())
	}

	return dbModel
}

// List 定时任务列表
func (service systemCornService) List(page request.PageReq, listReq system_schema.SystemCornListReq) (res response.PageResp, e error) {
	// 分页信息
	limit := page.PageSize
	offset := page.PageSize * (page.PageNo - 1)
	dbModel := service.GetModel(listReq)
	// 总数
	var count int64
	err := dbModel.Count(&count).Error
	if e = response.CheckErr(err, "失败"); e != nil {
		return
	}
	// 数据
	var modelList []system_model.SystemCorn
	err = dbModel.Limit(limit).Offset(offset).Order("id desc").Find(&modelList).Error
	if e = response.CheckErr(err, "查询失败"); e != nil {
		return
	}
	result := []system_schema.SystemCornResp{}
	convert_util.Copy(&result, modelList)
	return response.PageResp{
		PageNo:   page.PageNo,
		PageSize: page.PageSize,
		Count:    count,
		Lists:    result,
	}, nil
}

// ListAll 定时任务列表
func (service systemCornService) ListAll(listReq system_schema.SystemCornListReq) (res []system_schema.SystemCornResp, e error) {
	dbModel := service.GetModel(listReq)

	var modelList []system_model.SystemCorn

	err := dbModel.Find(&modelList).Error
	if e = response.CheckErr(err, "查询全部失败"); e != nil {
		return
	}
	convert_util.Copy(&res, modelList)
	return res, nil
}

// Detail 定时任务详情
func (service systemCornService) Detail(Id string) (res system_schema.SystemCornResp, e error) {
	var obj = system_model.SystemCorn{}
	err := service.CacheUtil.GetCache(Id, &obj)
	if err != nil {
		err := service.db.Where("id = ?", Id).Preload("CreatedByUser").First(&obj).Error
		if e = response.CheckDBErr(err, "数据不存在!", "获取详情失败"); e != nil {
			return
		}
		service.CacheUtil.SetCache(obj.Id, obj)
	}

	convert_util.Copy(&res, obj)
	return
}

// Add 定时任务新增
func (service systemCornService) Add(addReq system_schema.SystemCornAddReq, adminId string) (createId string, e error) {
	var obj system_model.SystemCorn
	convert_util.Copy(&obj, addReq)
	obj.CreatedBy.SetValue(adminId)
	err := service.db.Create(&obj).Error
	if err != nil {
		return "", err
	}
	service.CacheUtil.SetCache(obj.Id, obj)
	createId = obj.Id
	emitTaskChanged(obj.Id)
	return
}

// Edit 定时任务编辑
func (service systemCornService) Edit(editReq system_schema.SystemCornEditReq) (e error) {
	result := service.db.Model(&system_model.SystemCorn{}).Where("id = ?", editReq.Id).Updates(editReq)
	// MySQL 错误码（唯一键冲突、外键约束等）由统一出口翻译成业务文案，
	// 未知数据库错误由出口统一记录日志，此处不再重复记录
	if result.Error != nil {
		return result.Error
	}

	service.CacheUtil.RemoveCache(editReq.Id)
	emitTaskChanged(editReq.Id)
	return
}

// Del 定时任务删除
func (service systemCornService) Del(Id string) (e error) {
	var obj system_model.SystemCorn
	err := service.db.Where("id = ?", Id).First(&obj).Error
	// 校验
	if e = response.CheckDBErr(err, "数据不存在!", "查询数据失败"); e != nil {
		return
	}
	// 删除
	obj.IsDelete = 1
	obj.DeleteTime = util.NullTimeUtil.Now()
	err = service.db.Save(&obj).Error
	e = response.CheckErr(err, "删除失败")
	service.CacheUtil.RemoveCache(obj.Id)
	if e == nil {
		emitTaskChanged(obj.Id)
	}
	return
}

// DelBatch 批量删除
func (service systemCornService) DelBatch(Ids []string) (e error) {
	var obj system_model.SystemCorn
	err := service.db.Where("id in (?)", Ids).Delete(&obj).Error
	if err != nil {
		return err
	}
	// 删除缓存
	service.CacheUtil.RemoveCache(Ids...)
	emitTaskChanged("")
	return nil
}

// 获取Excel的列
func (service systemCornService) GetExcelCol() []excel_util.Col {
	var cols = []excel_util.Col{
		{Name: "任务名称", JsonTag: "task_name", Width: 15, Decode: x_null.DecodeString},
		{Name: "任务编码", JsonTag: "task_code", Width: 15, Decode: x_null.DecodeString},
		{Name: "corn表达式", JsonTag: "corn_expr", Width: 15, Decode: x_null.DecodeString},
		{Name: "状态", JsonTag: "status", Width: 15, Decode: x_null.DecodeInt64},
		{Name: "创建人", JsonTag: "created_by", Width: 15, Decode: x_null.DecodeString},
		{Name: "创建时间", JsonTag: "create_time", Width: 15, Decode: x_null.DecodeTime},
		{Name: "更新时间", JsonTag: "update_time", Width: 15, Decode: x_null.DecodeTime},
	}
	// 还可以考虑字典，请求下来加上 Replace 实现替换导出
	return cols
}

// ExportFile 定时任务导出
func (service systemCornService) ExportFile(listReq system_schema.SystemCornListReq) (res []system_schema.SystemCornResp, e error) {
	// 查询
	dbModel := service.GetModel(listReq)

	// 数据
	var modelList []system_model.SystemCorn
	err := dbModel.Order("id asc").Find(&modelList).Error
	if e = response.CheckErr(err, "查询失败"); e != nil {
		return
	}
	result := []system_schema.SystemCornResp{}
	convert_util.Copy(&result, modelList)
	return result, nil
}

// 导入
func (service systemCornService) ImportFile(importReq []system_schema.SystemCornResp) (e error) {
	var importData []system_model.SystemCorn
	convert_util.Copy(&importData, importReq)
	err := service.db.Create(&importData).Error
	e = response.CheckErr(err, "添加失败")
	if e == nil {
		emitTaskChanged("")
	}
	return e
}
