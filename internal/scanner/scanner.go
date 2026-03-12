// Package scanner 提供目录扫描和文件发现功能
package scanner

import (
	"io/fs"
	"path/filepath"
	"strings"
	"sync"
)

// Scanner 目录扫描器
type Scanner struct {
	rootPath   string
	recursive  bool
	fileFilter func(path string) bool
}

// NewScanner 创建目录扫描器
func NewScanner(rootPath string, recursive bool) *Scanner {
	return &Scanner{
		rootPath:  rootPath,
		recursive: recursive,
		fileFilter: func(path string) bool {
			ext := strings.ToLower(path)
			return strings.HasSuffix(ext, ".png") || strings.HasSuffix(ext, ".jpg") || strings.HasSuffix(ext, ".jpeg")
		},
	}
}

// Scan 扫描目录，返回所有图片文件路径
func (s *Scanner) Scan() ([]string, error) {
	var files []string
	var mu sync.Mutex

	var walkFn func(path string, d fs.DirEntry, err error) error
	walkFn = func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // 忽略错误，继续处理其他文件
		}

		if d.IsDir() {
			return nil
		}

		if s.fileFilter(path) {
			mu.Lock()
			files = append(files, path)
			mu.Unlock()
		}

		// 如果不是递归模式，且当前是根目录下的子目录，则跳过
		if !s.recursive && d.IsDir() && path != s.rootPath {
			return filepath.SkipDir
		}

		return nil
	}

	err := filepath.WalkDir(s.rootPath, walkFn)
	if err != nil {
		return nil, err
	}

	return files, nil
}
