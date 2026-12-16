package monitor_schema

import (
	"mime/multipart"
)

// MonitorErrorListReq 监控错误列表
type MonitorErrorListReq struct {
	PageNo          *int    `json:"page_no" form:"page_no"`                     // 页码
	PageSize        *int    `json:"page_size" form:"page_size"`                 // 每页数量
	ProjectKey      *string `json:"project_key" form:"project_key"`             // 项目key(项目uuid)
	EventType       *string `json:"event_type" form:"event_type"`               // 事件类型(SDK上报)
	Path            *string `json:"path" form:"path"`                           // URL地址
	Message         *string `json:"message" form:"message"`                     // 错误消息
	Stack           *string `json:"stack" form:"stack"`                         // 错误堆栈
	Md5             *string `json:"md5" form:"md5"`                             // 错误指纹(md5)
	CreateTimeStart *string `json:"create_time_start" form:"create_time_start"` // 创建时间起
	CreateTimeEnd   *string `json:"create_time_end" form:"create_time_end"`     // 创建时间止
}

// MonitorErrorListResp 监控错误列表返回
type MonitorErrorListResp struct {
	PageNo   int                `json:"page_no"`   // 页码
	PageSize int                `json:"page_size"` // 每页数量
	Count    int64              `json:"count"`     // 总数
	Lists    []MonitorErrorResp `json:"lists"`     // 列表
}

// MonitorErrorListAllResp 监控错误列表返回
type MonitorErrorListAllResp struct {
	Lists []MonitorErrorResp `json:"lists"` // 列表
}

// MonitorErrorResp 监控错误
type MonitorErrorResp struct {
	Id         string `json:"id"`                    // 主键
	ProjectKey string `json:"project_key"`           // 项目key(项目uuid)
	EventType  string `json:"event_type"`            // 事件类型(SDK上报)
	Path       string `json:"path"`                  // URL地址
	Message    string `json:"message"`               // 错误消息
	Stack      string `json:"stack"`                 // 错误堆栈
	Md5        string `json:"md5"`                   // 错误指纹(md5)
	CreateTime string `json:"create_time"`           // 创建时间
	UpdateTime string `json:"update_time"`           // 更新时间
	UserId     string `json:"user_id"`               // 用户id
	ClientId   string `json:"client_id"`             // sdk客户端id
	IsDelete   int    `json:"is_delete" enums:"0,1"` // 是否删除: 0=否, 1=是
}

// MonitorErrorDetailReq 监控错误详情
type MonitorErrorDetailReq struct {
	Id string `json:"id" form:"id" binding:"required"` // 错误记录ID
}

// MonitorErrorAddReq 监控错误新增
type MonitorErrorAddReq struct {
	ProjectKey string `json:"project_key"` // 项目key(项目uuid)
	EventType  string `json:"event_type"`  // 事件类型(SDK上报)
	Path       string `json:"path"`        // URL地址
	Message    string `json:"message"`     // 错误消息
	Stack      string `json:"stack"`       // 错误堆栈
	Md5        string `json:"md5"`         // 错误指纹(md5)
	ClientId   string `json:"client_id"`   // sdk客户端id
	UserId     string `json:"user_id"`     // 用户id
	Width      int    `json:"width"`       // 屏幕宽度
	Height     int    `json:"height"`      // 屏幕高度
}

// MonitorErrorEditReq 监控错误编辑
type MonitorErrorEditReq struct {
	Id         string `json:"id" binding:"required"` // 错误记录ID
	ProjectKey string `json:"project_key"`           // 项目key(项目uuid)
	EventType  string `json:"event_type"`            // 事件类型(SDK上报)
	Path       string `json:"path"`                  // URL地址
	Message    string `json:"message"`               // 错误消息
	Stack      string `json:"stack"`                 // 错误堆栈
	Md5        string `json:"md5"`                   // 错误指纹(md5)
	ClientId   string `json:"client_id"`             // sdk客户端id
	UserId     string `json:"user_id"`               // 用户id
	Width      int    `json:"width"`                 // 屏幕宽度
	Height     int    `json:"height"`                // 屏幕高度
}

// MonitorErrorDelReq 监控错误删除
type MonitorErrorDelReq struct {
	Id string `json:"id" form:"id" binding:"required"` // 错误记录ID
}

// MonitorErrorDelBatchReq 监控错误删除
type MonitorErrorDelBatchReq struct {
	Ids string `json:"ids" form:"ids" binding:"required"` // 错误记录ID列表(逗号分隔)
}

// MonitorErrorExportReq 监控错误导出
type MonitorErrorExportReq struct {
	ProjectKey      *string `json:"project_key" form:"project_key"`             // 项目key(项目uuid)
	EventType       *string `json:"event_type" form:"event_type"`               // 事件类型(SDK上报)
	Path            *string `json:"path" form:"path"`                           // URL地址
	Message         *string `json:"message" form:"message"`                     // 错误消息
	Stack           *string `json:"stack" form:"stack"`                         // 错误堆栈
	Md5             *string `json:"md5" form:"md5"`                             // 错误指纹(md5)
	CreateTimeStart *string `json:"create_time_start" form:"create_time_start"` // 创建时间起
	CreateTimeEnd   *string `json:"create_time_end" form:"create_time_end"`     // 创建时间止
}

// MonitorErrorImportReq 导入
type MonitorErrorImportReq struct {
	File *multipart.FileHeader `json:"file" form:"file"` // 导入文件
}
