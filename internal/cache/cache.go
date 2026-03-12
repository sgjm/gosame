// Package cache 提供缓存管理功能，使用 gob 二进制格式存储
package cache

import (
	"bufio"
	"encoding/gob"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gosame/internal/decoder"
)

// normalizePath 将路径转换为使用正斜杠（/）风格
func normalizePath(path string) string {
	return strings.ReplaceAll(path, "\\", "/")
}

const defaultCacheFileName = ".cache.sgc"

// Manager 缓存管理器
type Manager struct {
	mu          sync.RWMutex
	cache       map[string]*decoder.CacheEntry
	dirPath     string
	cachePath   string
	hasDirty    bool // 标记缓存是否有变更
	loadedCount int  // 加载时的缓存条目数量
}

// NewManager 创建缓存管理器，cacheFilePath 为自定义缓存文件路径，为空时使用当前工作目录下的默认路径
func NewManager(dirPath string, cacheFilePath string) *Manager {
	if cacheFilePath == "" {
		// 默认缓存文件在当前工作目录下
		cacheFilePath = defaultCacheFileName
	} else {
		// 如果指定了路径，确保是绝对路径或相对于当前工作目录
		if !filepath.IsAbs(cacheFilePath) {
			cwd, _ := os.Getwd()
			cacheFilePath = filepath.Join(cwd, cacheFilePath)
		}
	}
	return &Manager{
		cache:     make(map[string]*decoder.CacheEntry),
		dirPath:   dirPath,
		cachePath: cacheFilePath,
		hasDirty:  false,
	}
}

// Load 从文件加载缓存
func (m *Manager) Load() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	f, err := os.Open(m.cachePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // 缓存文件不存在，返回空缓存
		}
		return err
	}
	defer f.Close()

	reader := bufio.NewReader(f)
	dec := gob.NewDecoder(reader)

	// 读取缓存条目数量
	var count int
	err = dec.Decode(&count)
	if err != nil {
		if err == io.EOF {
			return nil // 空文件
		}
		return err
	}

	// 读取所有缓存条目
	for i := 0; i < count; i++ {
		var key string
		var entry decoder.CacheEntry
		if err := dec.Decode(&key); err != nil {
			return err
		}
		if err := dec.Decode(&entry); err != nil {
			return err
		}
		// 将缓存键转换为正斜杠格式
		m.cache[normalizePath(key)] = &entry
	}

	// 记录加载时的缓存条目数量
	m.loadedCount = len(m.cache)

	return nil
}

// Save 保存缓存到文件，如果缓存没有变更则不保存
func (m *Manager) Save() error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// 如果缓存没有变更，则不保存
	if !m.hasDirty {
		return nil
	}

	f, err := os.Create(m.cachePath)
	if err != nil {
		return err
	}
	defer f.Close()

	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)

	// 写入缓存条目数量
	if err := enc.Encode(len(m.cache)); err != nil {
		return err
	}

	// 写入所有缓存条目
	for key, entry := range m.cache {
		if err := enc.Encode(key); err != nil {
			return err
		}
		if err := enc.Encode(entry); err != nil {
			return err
		}
	}

	return writer.Flush()
}

// Get 获取缓存条目，使用三级比较策略（Size→Mtime→MD5）
// 如果文件不存在于缓存中，返回 nil
// 如果 Size 或 Mtime 不匹配，返回 nil（需要重新计算 MD5）
// 如果 Size 和 Mtime 都匹配，返回缓存条目（不需要计算 MD5）
func (m *Manager) Get(relPath string, size int64, mtime time.Time) *decoder.CacheEntry {
	m.mu.RLock()
	defer m.mu.RUnlock()

	entry, ok := m.cache[relPath]
	if !ok {
		return nil
	}

	// 第一级比较：文件大小
	if entry.Size != size {
		return nil
	}

	// 第二级比较：修改时间
	if !entry.Mtime.Equal(mtime.Truncate(time.Second)) {
		return nil
	}

	// Size 和 Mtime 都匹配，返回缓存条目（不需要重新计算 MD5）
	return entry
}

// Set 设置缓存条目
func (m *Manager) Set(relPath string, entry *decoder.CacheEntry) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 检查是否已存在相同的条目
	if existing, ok := m.cache[relPath]; ok {
		if existing.Size == entry.Size &&
			existing.Mtime.Equal(entry.Mtime) &&
			existing.MD5 == entry.MD5 {
			// 条目相同，不标记为 dirty
			return
		}
	}

	m.cache[relPath] = entry
	m.hasDirty = true // 标记缓存已变更
}

// ForceSet 强制设置缓存条目，总是标记为 dirty
// 用于更新缓存条目的元数据（如 Size/Mtime）而不改变内容哈希的情况
func (m *Manager) ForceSet(relPath string, entry *decoder.CacheEntry) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.cache[relPath] = entry
	m.hasDirty = true // 总是标记缓存已变更
}

// Has 检查缓存中是否存在某个条目
func (m *Manager) Has(relPath string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.cache[relPath]
	return ok
}

// GetEntry 获取缓存条目，不进行任何比较
// 如果文件不存在于缓存中，返回 nil
func (m *Manager) GetEntry(relPath string) *decoder.CacheEntry {
	m.mu.RLock()
	defer m.mu.RUnlock()
	entry, ok := m.cache[relPath]
	if !ok {
		return nil
	}
	return entry
}

// Delete 删除缓存条目
func (m *Manager) Delete(relPath string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.cache[relPath]; ok {
		delete(m.cache, relPath)
		m.hasDirty = true
	}
}

// GetCachePath 获取缓存文件路径
func (m *Manager) GetCachePath() string {
	return m.cachePath
}

// ListAllWithPaths 返回所有缓存条目及其路径
func (m *Manager) ListAllWithPaths() map[string]*decoder.CacheEntry {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string]*decoder.CacheEntry, len(m.cache))
	for path, entry := range m.cache {
		result[path] = entry
	}
	return result
}

// RemoveNotExists 移除不存在的文件缓存条目
// 返回是否删除了条目
func (m *Manager) RemoveNotExists(validPaths map[string]bool) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	removed := false
	for path := range m.cache {
		if !validPaths[path] {
			delete(m.cache, path)
			removed = true
			m.hasDirty = true
		}
	}
	return removed
}

// HasChanged 返回缓存是否有变更
func (m *Manager) HasChanged() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// 如果条目数量变化，说明有变更
	if len(m.cache) != m.loadedCount {
		return true
	}

	return m.hasDirty
}
