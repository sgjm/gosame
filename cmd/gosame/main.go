package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gosame/internal/cache"
	"gosame/internal/decoder"
	"gosame/internal/scanner"
	"gosame/internal/worker"
)

// normalizePath 将路径转换为使用正斜杠（/）风格
func normalizePath(path string) string {
	return strings.ReplaceAll(path, "\\", "/")
}

// parsePatterns 解析逗号分隔的模式字符串
func parsePatterns(patterns string) []string {
	if patterns == "" {
		return nil
	}
	parts := strings.Split(patterns, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

var (
	dirPath       string
	workers       int
	recursive     bool
	refresh       bool
	cacheFile     string
	listCache     string // 缓存列表输出文件路径，不指定则输出到 stdout
	update        bool   // 是否将变化结果写入缓存
	include       string // 包含的文件模式，逗号分隔，支持 glob 语法
	exclude       string // 排除的文件模式，逗号分隔，支持 glob 语法
	diff          bool   // 是否输出差异结果到标准输出
	same          bool   // 是否只输出一致性检查结果（ok/no）
)

func init() {
	flag.StringVar(&dirPath, "dir", "", "文件目录路径（必填）")
	flag.IntVar(&workers, "workers", 0, "并发 worker 数量，默认为 CPU 核心数*2")
	flag.BoolVar(&recursive, "recursive", true, "是否递归遍历子目录")
	flag.BoolVar(&refresh, "refresh", false, "强制刷新缓存（不加载已有缓存）")
	flag.StringVar(&cacheFile, "cache", "", "缓存文件路径，默认为当前工作目录下的.cache.sgc")
	flag.StringVar(&listCache, "list_cache", "", "将缓存内容以 CSV 格式输出到文件，不指定则输出到 stdout")
	flag.BoolVar(&update, "update", false, "将变化后的结果写入缓存文件")
	flag.StringVar(&include, "include", "", "包含的文件模式，逗号分隔，支持 glob 语法，例如：*.txt,*.log")
	flag.StringVar(&exclude, "exclude", "", "排除的文件模式，逗号分隔，支持 glob 语法，例如：*.tmp,*.bak")
	flag.BoolVar(&diff, "diff", false, "输出差异结果到标准输出，一行一个文件名（带修改标记）")
	flag.BoolVar(&same, "same", false, "只输出一致性检查结果：全一致输出 ok，否则输出 no（与 -diff 和 -update 互斥）")
}

func main() {
	flag.Parse()

	// 验证必填参数
	if dirPath == "" {
		fmt.Fprintln(os.Stderr, "错误：-dir 参数是必填的")
		flag.Usage()
		os.Exit(1)
	}

	// 参数互斥检查
	if same {
		if diff {
			fmt.Fprintln(os.Stderr, "错误：-same 参数不能与 -diff 参数同时使用")
			os.Exit(1)
		}
		if update {
			fmt.Fprintln(os.Stderr, "错误：-same 参数不能与 -update 参数同时使用")
			os.Exit(1)
		}
		if listCache != "" {
			fmt.Fprintln(os.Stderr, "错误：-same 参数不能与 -list_cache 参数同时使用")
			os.Exit(1)
		}
	}

	// 转换为绝对路径
	var err error
	dirPath, err = filepath.Abs(dirPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：无法获取目录绝对路径：%v\n", err)
		os.Exit(1)
	}

	// 检查目录是否存在
	info, err := os.Stat(dirPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：无法访问目录：%v\n", err)
		os.Exit(1)
	}
	if !info.IsDir() {
		fmt.Fprintf(os.Stderr, "错误：%s 不是目录\n", dirPath)
		os.Exit(1)
	}

	// 创建缓存管理器
	cacheMgr := cache.NewManager(dirPath, cacheFile)
	if !refresh {
		if err := cacheMgr.Load(); err != nil {
			fmt.Fprintf(os.Stderr, "警告：加载缓存失败：%v\n", err)
		}
	}

	// 解析 include 和 exclude 模式
	includePatterns := parsePatterns(include)
	excludePatterns := parsePatterns(exclude)

	// 扫描目录
	scan := scanner.NewScanner(dirPath, recursive, includePatterns, excludePatterns)
	files, err := scan.Scan()
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：扫描目录失败：%v\n", err)
		os.Exit(1)
	}

	// 构建实际文件的路径集合（用于检测已删除的文件）
	actualPaths := make(map[string]bool)
	for _, file := range files {
		relPath, err := filepath.Rel(dirPath, file)
		if err != nil {
			relPath = file
		}
		actualPaths[normalizePath(relPath)] = true
	}

	// 找出缓存中存在但实际已删除的文件
	cacheMap := cacheMgr.ListAllWithPaths()
	deletedPaths := make([]string, 0)
	for cachePath := range cacheMap {
		if !actualPaths[cachePath] {
			deletedPaths = append(deletedPaths, cachePath)
			// 如果开启了 update 参数，则从缓存中删除
			if update {
				cacheMgr.Delete(cachePath)
			}
		}
	}

	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "警告：未找到任何文件")
	}

	// 使用 worker pool 处理文件
	pool := worker.NewPool(workers, dirPath, cacheMgr)
	results := pool.Process(files)

	// 收集结果（只收集变化的文件）
	var changedPaths []string
	var errors []string
	for result := range results {
		if result == nil {
			// 文件与缓存一致，跳过
			continue
		}
		if result.Err != nil {
			errors = append(errors, fmt.Sprintf("处理文件失败：%v", result.Err))
		} else if result.Info != nil {
			// 添加状态标记前缀
			result.Info.Path = string(result.Info.ChangeType) + result.Info.Path
			changedPaths = append(changedPaths, result.Info.Path)
		}
	}

	// 添加已删除的文件到结果中
	for _, delPath := range deletedPaths {
		// 添加删除标记前缀
		changedPaths = append(changedPaths, string(decoder.ChangeTypeRemoved)+delPath)
	}

	// 保存缓存（只有在缓存有变更且开启了 update 参数时才保存）
	if update && cacheMgr.HasChanged() {
		if err := cacheMgr.Save(); err != nil {
			fmt.Fprintf(os.Stderr, "警告：保存缓存失败：%v\n", err)
		}
	}

	// 输出错误信息
	for _, errMsg := range errors {
		fmt.Fprintln(os.Stderr, errMsg)
	}

	// 使用 -same 参数时，只输出一致性检查结果
	if same {
		// 如果有任何变化（包括删除的文件），则输出 no
		if len(changedPaths) > 0 || len(deletedPaths) > 0 {
			fmt.Println("no")
		} else {
			fmt.Println("ok")
		}
		return
	}

	// 输出差异结果到标准输出
	if diff {
		// 排序后输出
		sort.Strings(changedPaths)
		for _, path := range changedPaths {
			fmt.Println(path)
		}
	}

	// 输出缓存列表
	if listCache != "" || diff {
		cacheMap := cacheMgr.ListAllWithPaths()
		// 获取所有路径并排序
		paths := make([]string, 0, len(cacheMap))
		for path := range cacheMap {
			paths = append(paths, path)
		}
		sort.Strings(paths)

		// 确定输出目标
		var out io.Writer = os.Stdout
		if listCache != "" {
			f, err := os.Create(listCache)
			if err != nil {
				fmt.Fprintf(os.Stderr, "错误：无法创建缓存列表文件：%v\n", err)
				os.Exit(1)
			}
			defer f.Close()
			out = f
		}

		// 输出 CSV 表头
		fmt.Fprintln(out, "path,size,mtime,md5")
		// 按排序后的路径输出缓存内容
		for _, path := range paths {
			entry := cacheMap[path]
			fmt.Fprintf(out, "%s,%d,%s,%s\n",
				normalizePath(path),
				entry.Size,
				entry.Mtime.Format("2006-01-02 15:04:05"),
				entry.MD5)
		}
	}
}
