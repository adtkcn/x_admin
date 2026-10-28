package ad_schema

import (
	"x_admin/core/request"

	"github.com/adtkcn/x_null"
)

// ============ 广告位 ============
// 查询条件统一用 x_null 类型：不传/空值均视为“不筛选”，无需哨兵值
type PositionListReq struct {
	Keyword x_null.String `json:"keyword" form:"keyword"` // 编码/名称(模糊)
	Type    x_null.String `json:"type" form:"type"`       // 展示类型
	Status  x_null.String `json:"status" form:"status"`   // 状态: 0停用 1启用
	request.PageReq
}

type PositionDetailReq struct {
	ID string `json:"id" form:"id" binding:"required"` // 主键
}

type PositionDelReq struct {
	ID string `json:"id" form:"id" binding:"required"` // 主键
}

type PositionAddReq struct {
	Code   string       `json:"code" form:"code" binding:"required,min=1,max=64"`  // 广告位编码(C端取数标识)
	Name   string       `json:"name" form:"name" binding:"required,min=1,max=255"` // 广告位名称
	Type   string       `json:"type" form:"type" binding:"required,max=16"`        // 展示类型(字典 ad_type)
	Width  x_null.Int64 `json:"width" form:"width"`                                // 建议宽度(px)，不填=不限
	Height x_null.Int64 `json:"height" form:"height"`                              // 建议高度(px)，不填=不限
	Remark string       `json:"remark" form:"remark" binding:"max=512"`            // 备注
	Status x_null.Int64 `json:"status" form:"status"`                              // 状态 1启用 0停用
}

type PositionEditReq struct {
	ID     string       `json:"id" form:"id" binding:"required"`                   // 主键
	Code   string       `json:"code" form:"code" binding:"required,min=1,max=64"`  // 广告位编码
	Name   string       `json:"name" form:"name" binding:"required,min=1,max=255"` // 广告位名称
	Type   string       `json:"type" form:"type" binding:"required,max=16"`        // 展示类型(字典 ad_type)
	Width  x_null.Int64 `json:"width" form:"width"`                                // 建议宽度(px)，不填=不限
	Height x_null.Int64 `json:"height" form:"height"`                              // 建议高度(px)，不填=不限
	Remark string       `json:"remark" form:"remark" binding:"max=512"`            // 备注
	Status x_null.Int64 `json:"status" form:"status"`                              // 状态 1启用 0停用
}

type PositionResp struct {
	ID         string       `json:"id"`          // 主键
	Code       string       `json:"code"`        // 广告位编码
	Name       string       `json:"name"`        // 广告位名称
	Type       string       `json:"type"`        // 展示类型
	Width      x_null.Int64 `json:"width"`       // 建议宽度(px)
	Height     x_null.Int64 `json:"height"`      // 建议高度(px)
	Remark     string       `json:"remark"`      // 备注
	Status     x_null.Int64 `json:"status"`      // 状态 1启用 0停用
	ViewCount  x_null.Int64 `json:"view_count"`  // 累计曝光
	ClickCount x_null.Int64 `json:"click_count"` // 累计点击
	CreateTime x_null.Time  `json:"create_time"` // 创建时间
	UpdateTime x_null.Time  `json:"update_time"` // 更新时间
}

// ============ C端取数 ============
// PositionAdResp 按广告位编码的公开取数结果：位置元信息 + 在投素材列表
type PositionAdResp struct {
	Code   string        `json:"code"`
	Name   string        `json:"name"`
	Type   string        `json:"type"`
	Width  x_null.Int64  `json:"width"`
	Height x_null.Int64  `json:"height"`
	Items  []ItemWebResp `json:"items"`
}

// ItemWebResp C端素材展示字段（不暴露归属/启停等管理列）
type ItemWebResp struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Image string `json:"image"`
	Link  string `json:"link"`
}

// ItemEventReq 曝光/点击上报入参
type ItemEventReq struct {
	ID string `json:"id" form:"id" binding:"required"` // 素材主键
}
