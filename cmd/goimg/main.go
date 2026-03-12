package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"goimg/internal/cache"
	"goimg/internal/decoder"
	"goimg/internal/output"
	"goimg/internal/scanner"
	"goimg/internal/worker"
)

// normalizePath 将路径转换为使用正斜杠（/）风格
func normalizePath(path string) string {
	return strings.ReplaceAll(path, "\\", "/")
}

var (
	dirPath    string
	basePath   string
	outputPath string
	format     string
	workers    int
	recursive  bool
	refresh    bool
	cacheFile  string
	listCache  bool
	useMD5     bool
)

func init() {
	flag.StringVar(&dirPath, "dir", "", "图片目录路径（必填）")
	flag.StringVar(&basePath, "base", "", "输出结果中路径的基础前缀")
	flag.StringVar(&outputPath, "output", "", "输出文件路径，不指定则输出到 stdout")
	flag.StringVar(&format, "format", "json", "输出格式（json/csv）")
	flag.IntVar(&workers, "workers", 0, "并发 worker 数量，默认为 CPU 核心数*2")
	flag.BoolVar(&recursive, "recursive", true, "是否递归遍历子目录")
	flag.BoolVar(&refresh, "refresh", false, "强制刷新缓存")
	flag.StringVar(&cacheFile, "cache", "", "缓存文件路径，默认为当前工作目录下的.goimg_cache.bin")
	flag.BoolVar(&listCache, "list_cache", false, "在结束后将缓存内容以 CSV 格式输出到控制台")
	flag.BoolVar(&useMD5, "md5", false, "在缓存和输出中增加图片文件二进制数据的 MD5 值")
}

func main() {
	flag.Parse()

	// 验证必填参数
	if dirPath == "" {
		fmt.Fprintln(os.Stderr, "错误：-dir 参数是必填的")
		flag.Usage()
		os.Exit(1)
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

	// 扫描目录
	scan := scanner.NewScanner(dirPath, recursive)
	files, err := scan.Scan()
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：扫描目录失败：%v\n", err)
		os.Exit(1)
	}

	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "警告：未找到任何图片文件")
	}

	// 清除已删除文件的缓存条目
	if !refresh {
		validPaths := make(map[string]bool)
		for _, file := range files {
			relPath, err := filepath.Rel(dirPath, file)
			if err != nil {
				relPath = file
			}
			validPaths[normalizePath(relPath)] = true
		}
		cacheMgr.RemoveNotExists(validPaths)
	}

	// 使用 worker pool 处理文件
	pool := worker.NewPool(workers, dirPath, cacheMgr, useMD5)
	results := pool.Process(files)

	// 收集结果
	var infos []*decoder.ImageInfo
	var errors []string
	for result := range results {
		if result.Err != nil {
			errors = append(errors, fmt.Sprintf("处理文件失败：%v", result.Err))
		} else {
			// 应用基础路径前缀，并转换为正斜杠风格
			if basePath != "" {
				result.Info.Path = normalizePath(filepath.Join(basePath, result.Info.Path))
			}
			infos = append(infos, result.Info)
		}
	}

	// 保存缓存（只有在缓存有变更时才保存）
	if cacheMgr.HasChanged() {
		if err := cacheMgr.Save(); err != nil {
			fmt.Fprintf(os.Stderr, "警告：保存缓存失败：%v\n", err)
		}
	}

	// 输出错误信息
	for _, errMsg := range errors {
		fmt.Fprintln(os.Stderr, errMsg)
	}

	// 输出缓存列表
	if listCache {
		cacheMap := cacheMgr.ListAllWithPaths()
		// 检查是否有 MD5 数据
		hasMD5 := false
		for _, entry := range cacheMap {
			if entry.MD5 != "" {
				hasMD5 = true
				break
			}
		}
		// 输出 CSV 表头
		if hasMD5 {
			fmt.Println("path,width,height,channels,format,size,mtime,md5")
		} else {
			fmt.Println("path,width,height,channels,format,size,mtime")
		}
		// 获取所有路径并排序
		paths := make([]string, 0, len(cacheMap))
		for path := range cacheMap {
			paths = append(paths, path)
		}
		sort.Strings(paths)
		// 按排序后的路径输出缓存内容
		for _, path := range paths {
			entry := cacheMap[path]
			if hasMD5 {
				fmt.Printf("%s,%d,%d,%d,%s,%d,%s,%s\n",
					normalizePath(path),
					entry.Width,
					entry.Height,
					entry.Channels,
					entry.Format,
					entry.Size,
					entry.Mtime.Format("2006-01-02 15:04:05"),
					entry.MD5)
			} else {
				fmt.Printf("%s,%d,%d,%d,%s,%d,%s\n",
					normalizePath(path),
					entry.Width,
					entry.Height,
					entry.Channels,
					entry.Format,
					entry.Size,
					entry.Mtime.Format("2006-01-02 15:04:05"))
			}
		}
	}

	// 格式化输出
	var out io.Writer = os.Stdout
	if outputPath != "" {
		f, err := os.Create(outputPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "错误：无法创建输出文件：%v\n", err)
			os.Exit(1)
		}
		defer f.Close()
		out = f
	}

	formatterFactory := &output.Factory{}
	formatter, err := formatterFactory.Create(format)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误：%v\n", err)
		os.Exit(1)
	}

	if err := formatter.Format(out, infos); err != nil {
		fmt.Fprintf(os.Stderr, "错误：格式化输出失败：%v\n", err)
		os.Exit(1)
	}
}
