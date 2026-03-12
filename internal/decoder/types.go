// Package decoder 提供图片尺寸和通道数解析功能
package decoder

import "time"

// ImageInfo 图片信息结构
type ImageInfo struct {
	Path     string `json:"path" csv:"path"`         // 文件路径
	Width    int    `json:"width" csv:"width"`       // 图片宽度
	Height   int    `json:"height" csv:"height"`     // 图片高度
	Channels int    `json:"channels" csv:"channels"` // 通道数量 (1=灰度，3=RGB，4=RGBA)
	Format   string `json:"format" csv:"format"`     // 图片格式 (PNG/JPEG)
	MD5      string `json:"md5,omitempty" csv:"md5"` // 文件 MD5 值（可选）
}

// CacheEntry 缓存条目结构
type CacheEntry struct {
	Size     int64     // 文件大小
	Mtime    time.Time // 修改时间
	Width    int       // 图片宽度
	Height   int       // 图片高度
	Channels int       // 通道数量
	Format   string    // 图片格式
	MD5      string    // 文件 MD5 值
}

// DecodeResult 解码结果
type DecodeResult struct {
	Info *ImageInfo
	Err  error
}
