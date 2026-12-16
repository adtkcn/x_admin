package ad_service

import (
	"x_admin/app/model/ad_model"
	"x_admin/app/schema/ad_schema"
	"x_admin/core"
	"x_admin/core/request"
	"x_admin/core/response"
	"x_admin/util/convert_util"

	"gorm.io/gorm"
)

var PositionService = NewPositionService()

func NewPositionService() *positionService {
	return &positionService{db: core.GetDB()}
}

type positionService struct {
	db *gorm.DB
}

// List 广告位分页列表
func (s positionService) List(page request.PageReq, listReq ad_schema.PositionListReq) (res response.PageResp, e error) {
	chain := s.db.Model(&ad_model.AdPosition{})
	if v := listReq.Keyword.ValueOrZero(); v != "" {
		chain = chain.Where("code like ? or name like ?", "%"+v+"%", "%"+v+"%")
	}
	if v := listReq.Type.ValueOrZero(); v != "" {
		chain = chain.Where("type = ?", v)
	}
	// 前端清空筛选项会传空串，x_null 视为“存在且非 null”，故按非空才拼接条件
	if v := listReq.Status.ValueOrZero(); v != "" {
		chain = chain.Where("status = ?", v)
	}
	var count int64
	if e = response.CheckErr(chain.Count(&count).Error, "统计广告位失败"); e != nil {
		return
	}
	var positions []ad_model.AdPosition
	if e = response.CheckErr(chain.Limit(page.PageSize).Offset(page.PageSize*(page.PageNo-1)).
		Order("create_time desc").Find(&positions).Error, "查询广告位失败"); e != nil {
		return
	}
	var list []ad_schema.PositionResp
	convert_util.Copy(&list, positions)
	return response.PageResp{
		PageNo:   page.PageNo,
		PageSize: page.PageSize,
		Count:    count,
		Lists:    list,
	}, nil
}

// All 表单下拉用：全部启用中的广告位
func (s positionService) All() (res []ad_schema.PositionResp, e error) {
	var positions []ad_model.AdPosition
	if e = response.CheckErr(s.db.Where("status = 1").Order("create_time desc").Find(&positions).Error, "查询广告位失败"); e != nil {
		return
	}
	convert_util.Copy(&res, positions)
	return
}

// Detail 广告位详情
func (s positionService) Detail(id string) (res ad_schema.PositionResp, e error) {
	var position ad_model.AdPosition
	if e = response.CheckDBErr(s.db.Where("id = ?", id).First(&position).Error, "广告位不存在!", "详情获取失败"); e != nil {
		return
	}
	convert_util.Copy(&res, position)
	return
}

// Add 新增广告位：编码全局唯一
// 唯一索引会命中软删记录，故查重走 Unscoped，避免占用编码时落到数据库报错而非友好提示
func (s positionService) Add(addReq ad_schema.PositionAddReq) (createId string, e error) {
	if r := s.db.Unscoped().Where("code = ?", addReq.Code).Limit(1).Find(&ad_model.AdPosition{}); r.RowsAffected > 0 {
		return "", response.AssertArgumentError.SetMessage("广告位编码已存在(含已删除记录)!")
	}
	var position ad_model.AdPosition
	convert_util.Copy(&position, addReq)
	e = response.CheckErr(s.db.Create(&position).Error, "添加失败")
	if e == nil {
		createId = position.ID
	}
	return
}

// Edit 编辑广告位：编码不得与其它位置冲突；计数字段由统计链路维护，人工编辑不覆盖
func (s positionService) Edit(editReq ad_schema.PositionEditReq) (e error) {
	var position ad_model.AdPosition
	if e = response.CheckDBErr(s.db.Where("id = ?", editReq.ID).First(&position).Error, "广告位不存在!", "编辑失败"); e != nil {
		return
	}
	if r := s.db.Unscoped().Where("code = ? AND id != ?", editReq.Code, editReq.ID).Limit(1).Find(&ad_model.AdPosition{}); r.RowsAffected > 0 {
		return response.AssertArgumentError.SetMessage("广告位编码已存在(含已删除记录)!")
	}
	convert_util.Copy(&position, editReq)
	e = response.CheckErr(s.db.Model(&position).Select("*").
		Omit("id", "create_time", "view_count", "click_count").
		Updates(position).Error, "编辑失败")
	return
}

// Del 删除广告位：存在素材（子表引用）时禁止删除
func (s positionService) Del(id string) (e error) {
	if r := s.db.Where("position_id = ?", id).Limit(1).Find(&ad_model.AdPositionItem{}); r.RowsAffected > 0 {
		return response.AssertArgumentError.SetMessage("该广告位下存在素材,请先移除!")
	}
	result := s.db.Where("id = ?", id).Delete(&ad_model.AdPosition{})
	if result.Error != nil {
		return response.CheckErr(result.Error, "删除失败")
	}
	if result.RowsAffected == 0 {
		return response.AssertArgumentError.SetMessage("广告位不存在!")
	}
	return
}

// GetByPositionCode C端按编码取数：位置启用中，其下启用且处于生效窗口的素材，按排序倒序；
// 宽高仅作建议尺寸随位置元信息一并返回，供前端等比裁剪
func (s positionService) GetByPositionCode(code string) (res ad_schema.PositionAdResp, e error) {
	var position ad_model.AdPosition
	if e = response.CheckDBErr(s.db.Where("code = ? AND status = 1", code).First(&position).Error, "广告位不存在或已停用!", "取数失败"); e != nil {
		return
	}
	convert_util.Copy(&res, position)
	var items []ad_model.AdPositionItem
	if e = response.CheckErr(s.db.Where(
		"position_id = ? AND status = 1"+
			" AND (start_time IS NULL OR start_time <= NOW())"+
			" AND (end_time IS NULL OR end_time >= NOW())",
		position.ID).
		Order("IFNULL(sort,0) desc, create_time desc").Find(&items).Error, "查询广告素材失败"); e != nil {
		return
	}
	res.Items = make([]ad_schema.ItemWebResp, 0, len(items))
	for _, it := range items {
		res.Items = append(res.Items, ad_schema.ItemWebResp{
			ID:    it.ID,
			Title: it.Title,
			Image: it.Image,
			Link:  it.Link,
		})
	}
	return
}
