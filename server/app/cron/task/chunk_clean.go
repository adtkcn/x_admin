package task

import "x_admin/plugin/storage"

// CleanChunkTmpDir 清理过期的分片临时目录。
func CleanChunkTmpDir() error {
	storage.CleanChunkTmpDir()
	return nil
}
