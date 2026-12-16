package ad_service

import (
	"strings"
	"x_admin/app/model/ad_model"
	"x_admin/app/schema/ad_schema"
	"x_admin/core"
	"x_admin/core/request"
	"x_admin/core/response"
	"x_admin/util/convert_util"

	"gorm.io/gorm"
)

var ItemService = NewItemService()

// AdTypeText 展示类型字典值：纯文字。该类型下素材直接以标题文字展示，无需图片
const AdTypeText = "text"

func NewItemService() *itemService {
	return &itemService{db: core.GetDB()}
}

type itemService struct {
	db *gorm.DB
}

// List 素材分页列表：按广告位过滤（子表模式，参照 fabu version 按 app_id 查子表）
func (s itemService) List(page request.PageReq, listReq ad_schema.ItemListReq) (res response.PageResp, e error) {
	chain := s.db.Model(&ad_model.AdPositionItem{})
	if v := listReq.PositionId.ValueOrZero(); v != "" {
		chain = chain.Where("position_id = ?", v)
	}
	if v := listReq.Title.ValueOrZero(); v != "" {
		chain = chain.Where("title like ?", "%"+v+"%")
	}
	// 前端清空筛选项会传空串，x_null 视为“存在且非 null”，故按非空才拼接条件
	if v := listReq.Status.ValueOrZero(); v != "" {
		chain = chain.Where("status = ?", v)
	}
	var count int64
	if e = response.CheckErr(chain.Count(&count).Error, "统计广告素材失败"); e != nil {
		return
	}
	var items []ad_model.AdPositionItem
	if e = response.CheckErr(chain.Limit(page.PageSize).Offset(page.PageSize*(page.PageNo-1)).
		Order("IFNULL(sort,0) desc, create_time desc").Find(&items).Error, "查询广告素材失败"); e != nil {
		return
	}
	var list []ad_schema.ItemResp
	convert_util.Copy(&list, items)
	return response.PageResp{
		PageNo:   page.PageNo,
		PageSize: page.PageSize,
		Count:    count,
		Lists:    list,
	}, nil
}

// Detail 素材详情
func (s itemService) Detail(id string) (res ad_schema.ItemResp, e error) {
	var item ad_model.AdPositionItem
	if e = response.CheckDBErr(s.db.Where("id = ?", id).First(&item).Error, "广告素材不存在!", "详情获取失败"); e != nil {
		return
	}
	convert_util.Copy(&res, item)
	return
}

// Add 新增素材：归属广告位必须存在，并按广告位展示类型校验必填项
func (s itemService) Add(addReq ad_schema.ItemAddReq) (createId string, e error) {
	var position ad_model.AdPosition
	if r := s.db.Where("id = ?", addReq.PositionId).Limit(1).Find(&position); r.RowsAffected == 0 {
		return "", response.AssertArgumentError.SetMessage("所属广告位不存在!")
	}
	if e = checkItemByType(position.Type, addReq.Image); e != nil {
		return
	}
	var item ad_model.AdPositionItem
	convert_util.Copy(&item, addReq)
	e = response.CheckErr(s.db.Create(&item).Error, "添加失败")
	if e == nil {
		createId = item.ID
	}
	return
}

// Edit 编辑素材：归属关系不随编辑变更（主从结构），计数字段由统计链路维护
func (s itemService) Edit(editReq ad_schema.ItemEditReq) (e error) {
	var item ad_model.AdPositionItem
	if e = response.CheckDBErr(s.db.Where("id = ?", editReq.ID).First(&item).Error, "广告素材不存在!", "编辑失败"); e != nil {
		return
	}
	var position ad_model.AdPosition
	if r := s.db.Select("type").Where("id = ?", item.PositionId.ValueOrZero()).Limit(1).Find(&position); r.RowsAffected == 0 {
		return response.AssertArgumentError.SetMessage("所属广告位不存在!")
	}
	if e = checkItemByType(position.Type, editReq.Image); e != nil {
		return
	}
	convert_util.Copy(&item, editReq)
	e = response.CheckErr(s.db.Model(&item).Select("*").
		Omit("id", "position_id", "create_time", "view_count", "click_count").
		Updates(item).Error, "编辑失败")
	return
}

// checkItemByType 按广告位展示类型校验素材必填项：纯文字类型以标题展示无需图片，其余类型必填图片
func checkItemByType(typ, image string) error {
	if typ == AdTypeText {
		return nil
	}
	if strings.TrimSpace(image) == "" {
		return response.AssertArgumentError.SetMessage("请上传素材图片!")
	}
	return nil
}

// Del 删除素材
func (s itemService) Del(id string) (e error) {
	result := s.db.Where("id = ?", id).Delete(&ad_model.AdPositionItem{})
	if result.Error != nil {
		return response.CheckErr(result.Error, "删除失败")
	}
	if result.RowsAffected == 0 {
		return response.AssertArgumentError.SetMessage("广告素材不存在!")
	}
	return
}

// Sort 拖拽排序：按传入 id 顺序重排 sort（越大越靠前，单条 CASE SQL 批量更新）
func (s itemService) Sort(ids []string) (e error) {
	if len(ids) == 0 {
		return
	}
	caseExpr := "CASE id"
	args := make([]interface{}, 0, len(ids)*2)
	for i, id := range ids {
		caseExpr += " WHEN ? THEN ?"
		args = append(args, id, len(ids)-i)
	}
	caseExpr += " ELSE sort END"
	if err := s.db.Model(&ad_model.AdPositionItem{}).
		Where("id in ?", ids).
		Update("sort", gorm.Expr(caseExpr, args...)).Error; err != nil {
		return response.CheckErr(err, "排序更新失败")
	}
	return
}

// RecordEvent 统计累加：曝光/点击直接 SQL 表达式自增素材计数，并同步累加所属广告位；
// 只做累计计数，无流水无去重
func (s itemService) RecordEvent(id string, view bool) (e error) {
	var item ad_model.AdPositionItem
	if e = response.CheckDBErr(s.db.Select("id, position_id").Where("id = ?", id).First(&item).Error, "广告素材不存在!", "统计上报失败"); e != nil {
		return
	}
	// 计数列可空（x_null），用表达式自增避开读改写的 nil 分支，同时防止并发丢更新
	inc := map[string]any{}
	if view {
		inc["view_count"] = gorm.Expr("IFNULL(view_count, 0) + 1")
	} else {
		inc["click_count"] = gorm.Expr("IFNULL(click_count, 0) + 1")
	}
	if e = response.CheckErr(s.db.Model(&ad_model.AdPositionItem{}).Where("id = ?", id).Updates(inc).Error, "素材统计累加失败"); e != nil {
		return
	}
	e = response.CheckErr(s.db.Model(&ad_model.AdPosition{}).Where("id = ?", item.PositionId).Updates(inc).Error, "广告位统计累加失败")
	return
}
