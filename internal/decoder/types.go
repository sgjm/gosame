// Package decoder 提供文件信息解析功能
package decoder

import "time"

// ChangeType 文件变更类型
type ChangeType string

const (
	ChangeTypeAdded    ChangeType = "+" // 新增文件
	ChangeTypeRemoved  ChangeType = "-" // 删除文件
	ChangeTypeModified ChangeType = "*" // 修改文件
)

// FileInfo 文件信息结构
type FileInfo struct {
	Path       string   `json:"path"` // 文件路径
	Size       int64    `json:"size"` // 文件大小
	MD5        string   `json:"md5"`  // 文件 MD5 值
	ChangeType ChangeType `json:"change_type"` // 变更类型
}

// CacheEntry 缓存条目结构
type CacheEntry struct {
	Size  int64     // 文件大小
	Mtime time.Time // 修改时间
	MD5   string    // 文件 MD5 值
}

// FileResult 文件处理结果
type FileResult struct {
	Info *FileInfo
	Err  error
}
