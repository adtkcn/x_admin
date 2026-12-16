package monitor_schema

import (
	"mime/multipart"
)

// MonitorProjectListReq 监控-项目列表
type MonitorProjectListReq struct {
	PageNo          *int    `json:"page_no" form:"page_no"`                     // 页码
	PageSize        *int    `json:"page_size" form:"page_size"`                 // 每页数量
	ProjectKey      *string `json:"project_key" form:"project_key"`             // 项目key(项目uuid)
	ProjectName     *string `json:"project_name" form:"project_name"`           // 项目名称
	ProjectType     *string `json:"project_type" form:"project_type"`           // 项目类型(go/java/web/node/php等)
	Status          *int    `json:"status" form:"status"`                       // 是否启用: 0=否, 1=是
	CreateTimeStart *string `json:"create_time_start" form:"create_time_start"` // 创建时间起
	CreateTimeEnd   *string `json:"create_time_end" form:"create_time_end"`     // 创建时间止
	UpdateTimeStart *string `json:"update_time_start" form:"update_time_start"` // 更新时间起
	UpdateTimeEnd   *string `json:"update_time_end" form:"update_time_end"`     // 更新时间止
}

// MonitorProjectListResp 监控-项目列表返回
type MonitorProjectListResp struct {
	PageNo   int                  `json:"page_no"`   // 页码
	PageSize int                  `json:"page_size"` // 每页数量
	Count    int64                `json:"count"`     // 总数
	Lists    []MonitorProjectResp `json:"lists"`     // 列表
}

// MonitorProjectListAllResp 监控-项目列表全部返回
type MonitorProjectListAllResp struct {
	Lists []MonitorProjectResp `json:"lists"` // 列表
}

// MonitorProjectResp 监控-项目
type MonitorProjectResp struct {
	Id          string `json:"id"`                    // 主键
	ProjectKey  string `json:"project_key"`           // 项目key(项目uuid)
	ProjectName string `json:"project_name"`          // 项目名称
	ProjectType string `json:"project_type"`          // 项目类型(go/java/web/node/php等)
	Status      int    `json:"status" enums:"0,1"`    // 是否启用: 0=否, 1=是
	CreateTime  string `json:"create_time"`           // 创建时间
	UpdateTime  string `json:"update_time"`           // 更新时间
	IsDelete    int    `json:"is_delete" enums:"0,1"` // 是否删除: 0=否, 1=是
}

// MonitorProjectDetailReq 监控-项目详情
type MonitorProjectDetailReq struct {
	Id string `json:"id" form:"id" binding:"required"` // 项目ID
}

// MonitorProjectAddReq 监控-项目新增
type MonitorProjectAddReq struct {
	ProjectKey  string `json:"project_key"`  // 项目key(项目uuid)
	ProjectName string `json:"project_name"` // 项目名称
	ProjectType string `json:"project_type"` // 项目类型(go/java/web/node/php等)
	Status      int    `json:"status"`       // 是否启用: 0=否, 1=是
}

// MonitorProjectEditReq 监控-项目编辑
type MonitorProjectEditReq struct {
	Id          string `json:"id" binding:"required"` // 项目ID
	ProjectKey  string `json:"project_key"`           // 项目key(项目uuid)
	ProjectName string `json:"project_name"`          // 项目名称
	ProjectType string `json:"project_type"`          // 项目类型(go/java/web/node/php等)
	Status      int    `json:"status"`                // 是否启用: 0=否, 1=是
}

// MonitorProjectDelReq 监控-项目删除
type MonitorProjectDelReq struct {
	Id string `json:"id" form:"id" binding:"required"` // 项目ID
}

// MonitorProjectDelBatchReq 监控-项目删除
type MonitorProjectDelBatchReq struct {
	Ids string `json:"ids" form:"ids" binding:"required"` // 项目ID列表(逗号分隔)
}

// MonitorProjectExportReq 监控-项目导出
type MonitorProjectExportReq struct {
	ProjectKey      *string `json:"project_key" form:"project_key"`             // 项目key(项目uuid)
	ProjectName     *string `json:"project_name" form:"project_name"`           // 项目名称
	ProjectType     *string `json:"project_type" form:"project_type"`           // 项目类型(go/java/web/node/php等)
	Status          *int    `json:"status" form:"status"`                       // 是否启用: 0=否, 1=是
	CreateTimeStart *string `json:"create_time_start" form:"create_time_start"` // 创建时间起
	CreateTimeEnd   *string `json:"create_time_end" form:"create_time_end"`     // 创建时间止
	UpdateTimeStart *string `json:"update_time_start" form:"update_time_start"` // 更新时间起
	UpdateTimeEnd   *string `json:"update_time_end" form:"update_time_end"`     // 更新时间止
}

// MonitorProjectImportReq 导入
type MonitorProjectImportReq struct {
	File *multipart.FileHeader `json:"file" form:"file"` // 导入文件
}
