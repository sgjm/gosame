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

	"goimg/internal/cache"
	"goimg/internal/decoder"
)

// normalizePath 将路径转换为使用正斜杠（/）风格
func normalizePath(path string) string {
	return strings.ReplaceAll(path, "\\", "/")
}

// Pool Worker Pool
type Pool struct {
	workerCount int
	decoder     *decoder.Factory
	cacheMgr    *cache.Manager
	dirPath     string
	useMD5      bool
}

// NewPool 创建 Worker Pool
func NewPool(workerCount int, dirPath string, cacheMgr *cache.Manager, useMD5 bool) *Pool {
	if workerCount <= 0 {
		workerCount = runtime.NumCPU() * 2
	}
	return &Pool{
		workerCount: workerCount,
		decoder:     &decoder.Factory{},
		cacheMgr:    cacheMgr,
		dirPath:     dirPath,
		useMD5:      useMD5,
	}
}

// Process 处理文件列表，返回图片信息通道
func (p *Pool) Process(files []string) <-chan *decoder.DecodeResult {
	results := make(chan *decoder.DecodeResult, len(files))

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
func (p *Pool) processFile(path string) *decoder.DecodeResult {
	// 获取文件信息
	info, err := os.Stat(path)
	if err != nil {
		return &decoder.DecodeResult{Err: err}
	}

	// 计算相对路径，并转换为正斜杠风格
	relPath, err := filepath.Rel(p.dirPath, path)
	if err != nil {
		relPath = path
	}
	relPath = normalizePath(relPath)

	// 检查缓存
	cacheEntry := p.cacheMgr.Get(relPath, info.Size(), info.ModTime())
	if cacheEntry != nil {
		result := &decoder.DecodeResult{
			Info: &decoder.ImageInfo{
				Path:     relPath,
				Width:    cacheEntry.Width,
				Height:   cacheEntry.Height,
				Channels: cacheEntry.Channels,
				Format:   cacheEntry.Format,
			},
		}
		// 如果需要 MD5 且缓存中有 MD5 值
		if p.useMD5 && cacheEntry.MD5 != "" {
			result.Info.MD5 = cacheEntry.MD5
		}
		return result
	}

	// 解码图片
	imgInfo, err := p.decoder.Decode(path)
	if err != nil {
		return &decoder.DecodeResult{Err: err}
	}

	// 使用相对路径
	imgInfo.Path = relPath

	// 计算 MD5
	var md5Str string
	if p.useMD5 {
		md5Str, err = calculateMD5(path)
		if err != nil {
			return &decoder.DecodeResult{Err: err}
		}
		imgInfo.MD5 = md5Str
	}

	// 更新缓存
	cacheEntryData := &decoder.CacheEntry{
		Size:     info.Size(),
		Mtime:    info.ModTime().Truncate(time.Second),
		Width:    imgInfo.Width,
		Height:   imgInfo.Height,
		Channels: imgInfo.Channels,
		Format:   imgInfo.Format,
		MD5:      md5Str,
	}
	p.cacheMgr.Set(relPath, cacheEntryData)

	return &decoder.DecodeResult{Info: imgInfo}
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
