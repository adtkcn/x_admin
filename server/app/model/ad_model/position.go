package ad_model

import (
	"uuid"

	"github.com/adtkcn/x_null"
	"gorm.io/gorm"
	"gorm.io/plugin/soft_delete"
)

// AdPosition 广告位表（主表：类型/宽高由广告位统一管理）
type AdPosition struct {
	ID         string                `gorm:"primarykey;type:char(36);comment:'主键'" json:"id"`
	Code       string                `gorm:"type:varchar(64);not null;default:'';uniqueIndex:idx_code;comment:'广告位编码'" json:"code"`
	Name       string                `gorm:"type:varchar(255);not null;default:'';comment:'广告位名称'" json:"name"`
	Type       string                `gorm:"type:varchar(16);not null;default:'';comment:'展示类型 banner/popup/splash'" json:"type"`
	Width      x_null.Int64          `gorm:"type:bigint;comment:'建议宽度(px)'" json:"width"`
	Height     x_null.Int64          `gorm:"type:bigint;comment:'建议高度(px)'" json:"height"`
	Remark     string                `gorm:"type:varchar(512);not null;default:'';comment:'备注'" json:"remark"`
	Status     x_null.Int64          `gorm:"type:bigint;comment:'状态 1启用 0停用'" json:"status"`
	ViewCount  x_null.Int64          `gorm:"type:bigint;comment:'累计曝光'" json:"view_count"`
	ClickCount x_null.Int64          `gorm:"type:bigint;comment:'累计点击'" json:"click_count"`
	IsDelete   soft_delete.DeletedAt `gorm:"not null;default:0;softDelete:flag,DeletedAtField:DeleteTime;comment:'是否删除'" json:"-"`
	CreateTime x_null.Time           `gorm:"autoCreateTime;not null;comment:'创建时间'" json:"create_time"`
	UpdateTime x_null.Time           `gorm:"autoUpdateTime;not null;comment:'更新时间'" json:"update_time"`
	DeleteTime x_null.Time           `gorm:"default:null;comment:'删除时间'" json:"-"`
}

func (AdPosition) TableName() string { return "x_ad_position" }

func (m *AdPosition) BeforeCreate(tx *gorm.DB) error {
	id := uuid.NewV7()
	m.ID = id.String()
	return nil
}
