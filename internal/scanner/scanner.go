// Package scanner 提供目录扫描和文件发现功能
package scanner

import (
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// compiledPattern 编译后的模式
type compiledPattern struct {
	regex *regexp.Regexp
}

// Scanner 目录扫描器
type Scanner struct {
	rootPath           string
	recursive          bool
	includePatterns    []string
	excludePatterns    []string
	includeCompiled    []*compiledPattern
	excludeCompiled    []*compiledPattern
}

// compilePattern 将 glob 模式转换为编译后的正则表达式
// 支持 ** 通配符匹配多级目录
func compilePattern(pattern string) (*compiledPattern, error) {
	// 将 glob 模式转换为正则表达式
	// 1. 转义正则特殊字符（除了 * 和 ?）
	regex := ""
	for i := 0; i < len(pattern); i++ {
		c := pattern[i]
		switch c {
		case '*':
			// 检查是否是 **
			if i+1 < len(pattern) && pattern[i+1] == '*' {
				// 跳过第二个 *
				i++
				// ** 匹配任意目录深度（包括空）
				regex += ".*"
			} else {
				// 单个 * 匹配除 / 外的任意字符
				regex += "[^/]*"
			}
		case '?':
			// ? 匹配除 / 外的单个字符
			regex += "[^/]"
		case '.', '+', '^', '$', '(', ')', '[', ']', '{', '}', '|':
			// 转义正则特殊字符
			regex += "\\" + string(c)
		default:
			regex += string(c)
		}
	}

	// 添加开始和结束锚点
	regex = "^" + regex + "$"

	re, err := regexp.Compile(regex)
	if err != nil {
		return nil, err
	}

	return &compiledPattern{regex: re}, nil
}

// NewScanner 创建目录扫描器
func NewScanner(rootPath string, recursive bool, includePatterns, excludePatterns []string) *Scanner {
	scanner := &Scanner{
		rootPath:        rootPath,
		recursive:       recursive,
		includePatterns: includePatterns,
		excludePatterns: excludePatterns,
		includeCompiled: make([]*compiledPattern, 0, len(includePatterns)),
		excludeCompiled: make([]*compiledPattern, 0, len(excludePatterns)),
	}

	// 预先编译 include 模式
	for _, pattern := range includePatterns {
		if compiled, err := compilePattern(pattern); err == nil {
			scanner.includeCompiled = append(scanner.includeCompiled, compiled)
		}
	}

	// 预先编译 exclude 模式
	for _, pattern := range excludePatterns {
		if compiled, err := compilePattern(pattern); err == nil {
			scanner.excludeCompiled = append(scanner.excludeCompiled, compiled)
		}
	}

	return scanner
}

// Scan 扫描目录，返回所有文件路径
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

		// 获取相对路径用于模式匹配
		relPath, err := filepath.Rel(s.rootPath, path)
		if err != nil {
			relPath = path
		}
		relPath = normalizePath(relPath)

		// 检查 exclude 模式
		if len(s.excludeCompiled) > 0 {
			for _, compiled := range s.excludeCompiled {
				// 使用预先编译的正则表达式匹配路径
				if compiled.regex.MatchString(relPath) {
					return nil // 排除该文件
				}
				// 也尝试匹配文件名
				if compiled.regex.MatchString(filepath.Base(path)) {
					return nil // 排除该文件
				}
			}
		}

		// 检查 include 模式
		if len(s.includeCompiled) > 0 {
			matched := false
			for _, compiled := range s.includeCompiled {
				// 使用预先编译的正则表达式匹配路径
				if compiled.regex.MatchString(relPath) {
					matched = true
					break
				}
				// 也尝试匹配文件名
				if compiled.regex.MatchString(filepath.Base(path)) {
					matched = true
					break
				}
			}
			if !matched {
				return nil // 不包含该文件
			}
		}

		// 接受该文件
		mu.Lock()
		files = append(files, path)
		mu.Unlock()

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

// normalizePath 将路径转换为使用正斜杠（/）风格
func normalizePath(path string) string {
	return strings.ReplaceAll(path, "\\", "/")
}
