package ad_schema

import (
	"x_admin/core/request"

	"github.com/adtkcn/x_null"
)

// ============ 广告素材（广告位子表） ============
type ItemListReq struct {
	PositionId x_null.String `json:"position_id" form:"position_id" swaggertype:"string"` // 广告位ID
	Title      x_null.String `json:"title" form:"title" swaggertype:"string"`             // 标题(模糊)
	Status     x_null.String `json:"status" form:"status" swaggertype:"string"`           // 状态: 0停用 1启用
	request.PageReq
}

type ItemDetailReq struct {
	ID string `json:"id" form:"id" binding:"required"` // 主键
}

type ItemDelReq struct {
	ID string `json:"id" form:"id" binding:"required"` // 主键
}

type ItemSortReq struct {
	Ids []string `json:"ids" form:"ids" binding:"required"` // 同一广告位下素材id，按拖拽后顺序排列
}

type ItemAddReq struct {
	PositionId string       `json:"position_id" form:"position_id" binding:"required"`   // 广告位ID
	Title      string       `json:"title" form:"title" binding:"required,min=1,max=255"` // 素材标题
	Image      string       `json:"image" form:"image" binding:"max=512"`                // 图片URL(图片类型必填，纯文字类型留空)
	Link       string       `json:"link" form:"link" binding:"max=512"`                  // 跳转地址
	Sort       x_null.Int64 `json:"sort" form:"sort" swaggertype:"integer"`              // 排序,越大越靠前
	StartTime  x_null.Time  `json:"start_time" form:"start_time" swaggertype:"string"`   // 生效开始时间,空=不限
	EndTime    x_null.Time  `json:"end_time" form:"end_time" swaggertype:"string"`       // 生效结束时间,空=不限
	Status     x_null.Int64 `json:"status" form:"status" swaggertype:"integer"`          // 状态 1启用 0停用
}

type ItemEditReq struct {
	ID        string       `json:"id" form:"id" binding:"required"`                     // 主键
	Title     string       `json:"title" form:"title" binding:"required,min=1,max=255"` // 素材标题
	Image     string       `json:"image" form:"image" binding:"max=512"`                // 图片URL(图片类型必填，纯文字类型留空)
	Link      string       `json:"link" form:"link" binding:"max=512"`                  // 跳转地址
	Sort      x_null.Int64 `json:"sort" form:"sort" swaggertype:"integer"`              // 排序,越大越靠前
	StartTime x_null.Time  `json:"start_time" form:"start_time" swaggertype:"string"`   // 生效开始时间,空=不限
	EndTime   x_null.Time  `json:"end_time" form:"end_time" swaggertype:"string"`       // 生效结束时间,空=不限
	Status    x_null.Int64 `json:"status" form:"status" swaggertype:"integer"`          // 状态 1启用 0停用
}

type ItemResp struct {
	ID         string        `json:"id"`                                       // 主键
	PositionId x_null.String `json:"position_id" swaggertype:"string"`         // 广告位ID
	Title      string        `json:"title"`                                    // 素材标题
	Image      string        `json:"image"`                                    // 图片URL
	Link       string        `json:"link"`                                     // 跳转地址
	Sort       x_null.Int64  `json:"sort" swaggertype:"integer"`               // 排序
	StartTime  x_null.Time   `json:"start_time" swaggertype:"string"`          // 生效开始时间
	EndTime    x_null.Time   `json:"end_time" swaggertype:"string"`            // 生效结束时间
	Status     x_null.Int64  `json:"status" swaggertype:"integer" enums:"0,1"` // 状态 1启用 0停用
	ViewCount  x_null.Int64  `json:"view_count" swaggertype:"integer"`         // 累计曝光
	ClickCount x_null.Int64  `json:"click_count" swaggertype:"integer"`        // 累计点击
	CreateTime x_null.Time   `json:"create_time" swaggertype:"string"`         // 创建时间
	UpdateTime x_null.Time   `json:"update_time" swaggertype:"string"`         // 更新时间
}
