package ad_model

import (
	"uuid"

	"github.com/adtkcn/x_null"
	"gorm.io/gorm"
	"gorm.io/plugin/soft_delete"
)

// AdPositionItem 广告素材表（广告位子表：一条素材只归属一个广告位）
type AdPositionItem struct {
	ID         string                `gorm:"primarykey;type:char(36);comment:'主键'" json:"id"`
	PositionId x_null.String         `gorm:"type:char(36);not null;default:'';index:idx_position;comment:'广告位id'" json:"position_id"`
	Title      string                `gorm:"type:varchar(255);not null;default:'';comment:'素材标题'" json:"title"`
	Image      string                `gorm:"type:varchar(512);not null;default:'';comment:'图片URL'" json:"image"`
	Link       string                `gorm:"type:varchar(512);not null;default:'';comment:'跳转地址'" json:"link"`
	Sort       x_null.Int64          `gorm:"type:bigint;comment:'排序,越大越靠前'" json:"sort"`
	StartTime  x_null.Time           `gorm:"default:null;comment:'生效开始时间,空=不限'" json:"start_time"`
	EndTime    x_null.Time           `gorm:"default:null;comment:'生效结束时间,空=不限'" json:"end_time"`
	Status     x_null.Int64          `gorm:"type:bigint;comment:'状态 1启用 0停用'" json:"status"`
	ViewCount  x_null.Int64          `gorm:"type:bigint;comment:'累计曝光'" json:"view_count"`
	ClickCount x_null.Int64          `gorm:"type:bigint;comment:'累计点击'" json:"click_count"`
	IsDelete   soft_delete.DeletedAt `gorm:"not null;default:0;softDelete:flag,DeletedAtField:DeleteTime;comment:'是否删除'" json:"-"`
	CreateTime x_null.Time           `gorm:"autoCreateTime;not null;comment:'创建时间'" json:"create_time"`
	UpdateTime x_null.Time           `gorm:"autoUpdateTime;not null;comment:'更新时间'" json:"update_time"`
	DeleteTime x_null.Time           `gorm:"default:null;comment:'删除时间'" json:"-"`
}

func (AdPositionItem) TableName() string { return "x_ad_position_item" }

func (m *AdPositionItem) BeforeCreate(tx *gorm.DB) error {
	id := uuid.NewV7()
	m.ID = id.String()
	return nil
}
