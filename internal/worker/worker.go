// Package worker 提供并发处理功能
package worker

import (
	"crypto/md5"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"gosame/internal/cache"
	"gosame/internal/decoder"
)

// normalizePath 将路径转换为使用正斜杠（/）风格
func normalizePath(path string) string {
	return strings.ReplaceAll(path, "\\", "/")
}

// Pool Worker Pool
type Pool struct {
	workerCount int
	cacheMgr    *cache.Manager
	dirPath     string
}

// NewPool 创建 Worker Pool
func NewPool(workerCount int, dirPath string, cacheMgr *cache.Manager) *Pool {
	if workerCount <= 0 {
		workerCount = runtime.NumCPU() * 2
	}
	return &Pool{
		workerCount: workerCount,
		cacheMgr:    cacheMgr,
		dirPath:     dirPath,
	}
}

// Process 处理文件列表，返回变化的文件信息通道
// 如果文件与缓存一致，则不返回任何信息
func (p *Pool) Process(files []string) <-chan *decoder.FileResult {
	results := make(chan *decoder.FileResult, len(files))

	var wg sync.WaitGroup
	taskChan := make(chan string, p.workerCount)

	// 启动 worker
	for i := 0; i < p.workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for path := range taskChan {
				result := p.processFile(path)
				results <- result
			}
		}()
	}

	// 发送任务
	go func() {
		for _, file := range files {
			taskChan <- file
		}
		close(taskChan)
		wg.Wait()
		close(results)
	}()

	return results
}

// processFile 处理单个文件
// 如果文件与缓存一致，返回 nil
// 如果文件与缓存不一致或不在缓存中，返回文件信息
func (p *Pool) processFile(path string) *decoder.FileResult {
	// 获取文件信息
	info, err := os.Stat(path)
	if err != nil {
		return &decoder.FileResult{Err: err}
	}

	// 计算相对路径，并转换为正斜杠风格
	relPath, err := filepath.Rel(p.dirPath, path)
	if err != nil {
		relPath = path
	}
	relPath = normalizePath(relPath)

	// 检查缓存是否存在
	cacheExists := p.cacheMgr.Has(relPath)

	// 获取缓存条目（用于后续 MD5 比较）
	cacheEntry := p.cacheMgr.GetEntry(relPath)

	// 三级比较策略：Size→Mtime→MD5
	// Get 方法已经实现了 Size 和 Mtime 的比较
	cacheHit := p.cacheMgr.Get(relPath, info.Size(), info.ModTime())
	if cacheHit != nil {
		// Size 和 Mtime 都匹配，缓存命中，文件未变化
		return nil
	}

	// 缓存未命中或 Size/Mtime 不匹配，需要计算 MD5
	md5Str, err := calculateMD5(path)
	if err != nil {
		return &decoder.FileResult{Err: err}
	}

	// 检查 MD5 是否与缓存一致（如果缓存中有 MD5）
	if cacheEntry != nil && cacheEntry.MD5 != "" && cacheEntry.MD5 == md5Str {
		// MD5 一致，说明文件内容未变化，只是 Size 或 Mtime 有变化
		// 视为文件未变化，但需要更新缓存中的 Size 和 Mtime
		// 使用 ForceSet 确保缓存被更新并标记为 dirty
		cacheEntryData := &decoder.CacheEntry{
			Size:  info.Size(),
			Mtime: info.ModTime().Truncate(time.Second),
			MD5:   md5Str,
		}
		p.cacheMgr.ForceSet(relPath, cacheEntryData)
		return nil
	}

	// 确定变更类型
	changeType := decoder.ChangeTypeModified
	if !cacheExists {
		changeType = decoder.ChangeTypeAdded
	}

	// 文件确实发生了变化，或不在缓存中
	result := &decoder.FileResult{
		Info: &decoder.FileInfo{
			Path:       relPath,
			Size:       info.Size(),
			MD5:        md5Str,
			ChangeType: changeType,
		},
	}

	// 更新缓存
	cacheEntryData := &decoder.CacheEntry{
		Size:  info.Size(),
		Mtime: info.ModTime().Truncate(time.Second),
		MD5:   md5Str,
	}
	p.cacheMgr.Set(relPath, cacheEntryData)

	return result
}

// calculateMD5 计算文件的 MD5 值（十六进制字符串）
func calculateMD5(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := md5.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}
