package monitor_schema

import (
	"mime/multipart"
)

// MonitorClientListReq 监控-客户端信息列表
type MonitorClientListReq struct {
	PageNo          *int    `json:"page_no" form:"page_no"`                     // 页码
	PageSize        *int    `json:"page_size" form:"page_size"`                 // 每页数量
	ProjectKey      *string `json:"project_key" form:"project_key"`             // 项目key(项目uuid)
	ClientId        *string `json:"client_id" form:"client_id"`                 // sdk客户端id
	UserId          *string `json:"user_id" form:"user_id"`                     // 用户id
	Os              *string `json:"os" form:"os"`                               // 操作系统
	Browser         *string `json:"browser" form:"browser"`                     // 浏览器
	Country         *string `json:"country" form:"country"`                     // 国家
	Province        *string `json:"province" form:"province"`                   // 省份
	City            *string `json:"city" form:"city"`                           // 城市
	Operator        *string `json:"operator" form:"operator"`                   // 运营商
	Ip              *string `json:"ip" form:"ip"`                               // IP地址
	Ua              *string `json:"ua" form:"ua"`                               // 用户代理(ua)
	CreateTimeStart *string `json:"create_time_start" form:"create_time_start"` // 创建时间起
	CreateTimeEnd   *string `json:"create_time_end" form:"create_time_end"`     // 创建时间止
}

// MonitorClientListResp 监控-客户端信息列表返回
type MonitorClientListResp struct {
	PageNo   int                 `json:"page_no"`   // 页码
	PageSize int                 `json:"page_size"` // 每页数量
	Count    int64               `json:"count"`     // 总数
	Lists    []MonitorClientResp `json:"lists"`     // 列表
}

// MonitorClientListAllResp 监控-客户端信息列表全部返回
type MonitorClientListAllResp struct {
	Lists []MonitorClientResp `json:"lists"` // 列表
}

// MonitorClientResp 监控-客户端信息
type MonitorClientResp struct {
	Id         string `json:"id"`                    // 主键
	ProjectKey string `json:"project_key"`           // 项目key(项目uuid)
	ClientId   string `json:"client_id"`             // sdk客户端id
	UserId     string `json:"user_id"`               // 用户id
	Os         string `json:"os"`                    // 操作系统
	Browser    string `json:"browser"`               // 浏览器
	Country    string `json:"country"`               // 国家
	Province   string `json:"province"`              // 省份
	City       string `json:"city"`                  // 城市
	Operator   string `json:"operator"`              // 运营商
	Ip         string `json:"ip"`                    // IP地址
	Ua         string `json:"ua"`                    // 用户代理(ua)
	CreateTime string `json:"create_time"`           // 创建时间
	UpdateTime string `json:"update_time"`           // 更新时间
	Width      int    `json:"width"`                 // 屏幕宽度
	Height     int    `json:"height"`                // 屏幕高度
	IsDelete   int    `json:"is_delete" enums:"0,1"` // 是否删除: 0=否, 1=是
}

// MonitorClientDetailReq 监控-客户端信息详情
type MonitorClientDetailReq struct {
	Id string `json:"id" form:"id" binding:"required"` // 客户端记录ID
}

// MonitorClientAddReq 监控-客户端信息新增
type MonitorClientAddReq struct {
	ProjectKey string `json:"project_key" binding:"required"` // 项目key(项目uuid)
	ClientId   string `json:"client_id" binding:"required"`   // sdk客户端id
	UserId     string `json:"user_id"`                        // 用户id
	Os         string `json:"os"`                             // 操作系统
	Browser    string `json:"browser"`                        // 浏览器
	Ip         string `json:"ip"`                             // IP地址
	Ua         string `json:"ua"`                             // 用户代理(ua)
	Width      int    `json:"width"`                          // 屏幕宽度
	Height     int    `json:"height"`                         // 屏幕高度
}

// MonitorClientEditReq 监控-客户端信息编辑
type MonitorClientEditReq struct {
	Id         string `json:"id" binding:"required"` // 客户端记录ID
	ProjectKey string `json:"project_key"`           // 项目key(项目uuid)
	ClientId   string `json:"client_id"`             // sdk客户端id
	UserId     string `json:"user_id"`               // 用户id
	Os         string `json:"os"`                    // 操作系统
	Browser    string `json:"browser"`               // 浏览器
	Ip         string `json:"ip"`                    // IP地址
	Ua         string `json:"ua"`                    // 用户代理(ua)
	Width      int    `json:"width"`                 // 屏幕宽度
	Height     int    `json:"height"`                // 屏幕高度
}

// MonitorClientDelReq 监控-客户端信息删除
type MonitorClientDelReq struct {
	Id string `json:"id" form:"id" binding:"required"` // 客户端记录ID
}

// MonitorClientDelBatchReq 监控-客户端信息删除
type MonitorClientDelBatchReq struct {
	Ids string `json:"ids" form:"ids" binding:"required"` // 客户端记录ID列表(逗号分隔)
}

// MonitorClientErrorUsersReq 监控-客户端信息错误用户列表
type MonitorClientErrorUsersReq struct {
	Id string `json:"id" form:"id" binding:"required"` // 客户端记录ID
}

// MonitorClientExportReq 监控-客户端信息导出
type MonitorClientExportReq struct {
	ProjectKey      *string `json:"project_key" form:"project_key"`             // 项目key(项目uuid)
	ClientId        *string `json:"client_id" form:"client_id"`                 // sdk客户端id
	Os              *string `json:"os" form:"os"`                               // 操作系统
	Browser         *string `json:"browser" form:"browser"`                     // 浏览器
	Ua              *string `json:"ua" form:"ua"`                               // 用户代理(ua)
	CreateTimeStart *string `json:"create_time_start" form:"create_time_start"` // 创建时间起
	CreateTimeEnd   *string `json:"create_time_end" form:"create_time_end"`     // 创建时间止
}

// MonitorClientImportReq 导入
type MonitorClientImportReq struct {
	File *multipart.FileHeader `json:"file" form:"file"` // 导入文件
}
