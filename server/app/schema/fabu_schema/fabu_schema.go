package fabu_schema

// ============ 应用 ============
type FabuAppDelReq struct {
	ID string `json:"id" form:"id" binding:"required"` // 应用ID
}

type FabuAppListReq struct {
	Keyword  string `json:"keyword" form:"keyword"`   // 关键词(应用名称模糊)
	PageNo   int    `json:"pageNo" form:"pageNo"`     // 页码
	PageSize int    `json:"pageSize" form:"pageSize"` // 每页数量
}

type FabuAppResp struct {
	ID            string `json:"id"`                           // 应用ID
	Name          string `json:"name"`                         // 应用名称
	Platform      string `json:"platform" enums:"android,ios"` // 平台(android/ios)
	BundleId      string `json:"bundle_id"`                    // 应用包名
	BundleName    string `json:"bundle_name"`                  // BundleName
	ShortUrl      string `json:"short_url"`                    // 短链地址
	Icon          string `json:"icon"`                         // 图标URL
	DownloadTimes int    `json:"download_times"`               // 累计下载次数
	CreateTime    string `json:"create_time"`                  // 创建时间
}

// ============ 版本 ============
type FabuVersionListReq struct {
	AppId    string `json:"app_id" form:"app_id" binding:"required"` // 应用ID
	PageNo   int    `json:"pageNo" form:"pageNo"`                    // 页码
	PageSize int    `json:"pageSize" form:"pageSize"`                // 每页数量
}

type FabuVersionReleaseReq struct {
	AppId string `json:"app_id" form:"app_id" binding:"required"` // 应用ID
	ID    string `json:"id" form:"id" binding:"required"`         // 版本ID
}

type FabuVersionGrayReq struct {
	AppId string `json:"app_id" form:"app_id" binding:"required"` // 应用ID
	ID    string `json:"id" form:"id" binding:"required"`         // 版本ID
	Gray  bool   `json:"gray" form:"gray"`                        // 是否灰度发布
}

type FabuVersionUpdateModeReq struct {
	AppId      string `json:"app_id" form:"app_id" binding:"required"` // 应用ID
	ID         string `json:"id" form:"id" binding:"required"`         // 版本ID
	UpdateMode int    `json:"update_mode" form:"update_mode"`          // 更新方式(0普通 1强制)
}

type FabuVersionDelReq struct {
	AppId string `json:"app_id" form:"app_id" binding:"required"` // 应用ID
	ID    string `json:"id" form:"id" binding:"required"`         // 版本ID
}

type FabuVersionResp struct {
	ID            string `json:"id"`                      // 版本ID
	AppId         string `json:"app_id"`                  // 应用ID
	Version       string `json:"version"`                 // 版本号
	VersionCode   int    `json:"version_code"`            // 版本code
	Size          int64  `json:"size"`                    // 包大小(字节)
	Md5           string `json:"md5"`                     // 文件MD5
	DownloadUrl   string `json:"download_url"`            // 下载地址
	InstallUrl    string `json:"install_url"`             // 安装地址(iOS plist)
	Released      bool   `json:"released"`                // 是否已发布
	UpdateMode    int    `json:"update_mode" enums:"0,1"` // 更新方式(0普通 1强制)
	Gray          bool   `json:"gray"`                    // 是否灰度发布
	DownloadTimes int    `json:"download_times"`          // 下载次数
	CreateTime    string `json:"create_time"`             // 创建时间
}

// ============ wgt（版本子表） ============
type FabuWgtListReq struct {
	VersionId string `json:"version_id" form:"version_id" binding:"required"` // 所属版本ID
	PageNo    int    `json:"pageNo" form:"pageNo"`                            // 页码
	PageSize  int    `json:"pageSize" form:"pageSize"`                        // 每页数量
}

type FabuWgtDelReq struct {
	ID string `json:"id" form:"id" binding:"required"` // wgt记录ID
}

// FabuWgtUploadReq 分片上传完成后，后端按文件引用解析 manifest 并登记 wgt 记录
type FabuWgtUploadReq struct {
	VersionId  string `json:"version_id" form:"version_id" binding:"required"`     // 所属版本ID
	FileHashId string `json:"file_hash_id" form:"file_hash_id" binding:"required"` // 分片上传注册的文件哈希ID
	FileName   string `json:"file_name" form:"file_name" binding:"required"`       // 原始文件名（含 .wgt 扩展名）
}

// FabuWgtReleaseReq 切换热更新包发布状态（released 为目标状态）
type FabuWgtReleaseReq struct {
	ID       string `json:"id" form:"id" binding:"required"` // wgt记录ID
	Released bool   `json:"released" form:"released"`        // 目标发布状态(true已发布 false未发布)
}

type FabuWgtResp struct {
	ID          string `json:"id"`           // wgt记录ID
	AppId       string `json:"app_id"`       // 应用ID
	VersionId   string `json:"version_id"`   // 所属版本ID
	Version     string `json:"version"`      // 版本号
	VersionCode int    `json:"version_code"` // 版本code
	DownloadUrl string `json:"download_url"` // 下载地址
	Md5         string `json:"md5"`          // 文件MD5
	Size        int64  `json:"size"`         // 包大小(字节)
	Released    bool   `json:"released"`     // 是否已发布
	CreateTime  string `json:"create_time"`  // 创建时间
}

// ============ 上传返回 ============
type FabuUploadResp struct {
	AppId     string `json:"app_id"`     // 应用ID
	VersionId string `json:"version_id"` // 版本ID
	IsNewApp  bool   `json:"is_new_app"` // 是否新建应用
}

// FabuVersionUploadReq 分片上传完成后，后端按文件引用解析并建应用/版本
type FabuVersionUploadReq struct {
	FileHashId string `json:"file_hash_id" form:"file_hash_id" binding:"required"` // 分片上传注册的文件哈希ID
	FileName   string `json:"file_name" form:"file_name" binding:"required"`       // 原始文件名（含 .ipa/.apk 扩展名）
}

// ============ 检查更新 ============
// FabuCheckUpdateResp 检查更新返回：update=true 时 type 标明更新方式（app 全量包 / wgt 热更包），仅对应数据块有值；
// 示例：{"update":true,"type":"app","app":{...}} / {"update":true,"type":"wgt","wgt":{...}} / {"update":false}
type FabuCheckUpdateResp struct {
	Update bool           `json:"update"`                         // 是否有更新
	Type   string         `json:"type,omitempty" enums:"app,wgt"` // 更新方式(app全量包 wgt热更包)
	App    *FabuAppUpdate `json:"app,omitempty"`                  // 全量包更新信息(仅type=app时有值)
	Wgt    *FabuWgtUpdate `json:"wgt,omitempty"`                  // 热更包更新信息(仅type=wgt时有值)
}

// FabuAppUpdate 全量安装包更新信息
type FabuAppUpdate struct {
	Version     string `json:"version"`      // 版本号
	VersionCode int    `json:"version_code"` // 版本code
	DownloadUrl string `json:"download_url"` // 下载地址
	InstallUrl  string `json:"install_url"`  // 安装地址(iOS plist)
	UpdateMode  int    `json:"update_mode"`  // 更新方式(0普通 1强制)
}

// FabuWgtUpdate 热更新包更新信息
type FabuWgtUpdate struct {
	Version     string `json:"version"`      // 版本号
	VersionCode int    `json:"version_code"` // 版本code
	DownloadUrl string `json:"download_url"` // 下载地址
	Md5         string `json:"md5"`          // 文件MD5
	Size        int64  `json:"size"`         // 包大小(字节)
}

// ============ 公开下载页 ============
// FabuDownloadResp 下载页展示的应用与当前发布版本信息
type FabuDownloadResp struct {
	AppId         string `json:"app_id"`         // 应用ID
	VersionId     string `json:"version_id"`     // 版本ID
	Name          string `json:"name"`           // 应用名称
	Platform      string `json:"platform"`       // 平台(android/ios)
	BundleId      string `json:"bundle_id"`      // 应用包名
	Icon          string `json:"icon"`           // 图标URL
	Version       string `json:"version"`        // 版本号
	VersionCode   int    `json:"version_code"`   // 版本code
	Size          int64  `json:"size"`           // 包大小(字节)
	DownloadUrl   string `json:"download_url"`   // 下载地址
	InstallUrl    string `json:"install_url"`    // 安装地址(iOS plist)
	DownloadTimes int    `json:"download_times"` // 下载次数
	HasVersion    bool   `json:"has_version"`    // 是否已有发布版本（无则不可下载）
}
