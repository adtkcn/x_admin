package common_schema

// CommonFileHashAddReq 新增文件哈希记录请求
type CommonFileHashAddReq struct {
	FileMd5  string `json:"file_md5" binding:"required"`  // 文件MD5
	FileSize int64  `json:"file_size" binding:"required"` // 文件大小
	FilePath string `json:"file_path" binding:"required"` // 文件路径
	Ext      string `json:"ext"`                          // 文件扩展名
}

// CommonFileHashResp 文件哈希记录响应
type CommonFileHashResp struct {
	ID       string `json:"id"`        // 主键
	FileMd5  string `json:"file_md5"`  // 文件MD5
	FileSize int64  `json:"file_size"` // 文件大小
	FilePath string `json:"file_path"` // 文件路径
	Ext      string `json:"ext"`       // 文件扩展名
}
