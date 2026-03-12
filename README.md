# goimg - 图片尺寸信息收集工具

一个用 Go 编写的高性能图片尺寸信息收集工具，支持 PNG 和 JPEG 格式。

## 特性

- **最小 IO 操作**：只读取文件头部获取尺寸信息，不加载整个文件
  - PNG: 仅读取前 26 字节
  - JPEG: 仅读取 SOF 标记，通常 2-10KB
- **最小内存成本**：流式处理，不缓存文件内容
- **并发处理**：使用 worker pool 模式，可配置并发数量
- **缓存支持**：使用 gob 二进制格式缓存结果，基于文件大小和修改时间验证
- **多种输出格式**：支持 JSON 和 CSV 格式
- **递归遍历**：支持递归遍历子目录

## 安装

```bash
# 克隆或下载代码后，编译

# Windows
build.bat
# 或
go build -ldflags="-s -w" -o goimg.exe ./cmd/goimg

# macOS / Linux
chmod +x build.sh
./build.sh
# 或
go build -ldflags="-s -w" -o goimg ./cmd/goimg
```

## 使用方法

```bash
goimg.exe -dir <图片目录> [选项]
```

### 命令行参数

| 参数 | 说明 | 默认值 |
|------|------|--------|
| `-dir` | 图片目录路径（必填） | - |
| `-base` | 输出结果中路径的基础前缀 | - |
| `-output` | 输出文件路径，不指定则输出到 stdout | stdout |
| `-format` | 输出格式（json/csv） | json |
| `-workers` | 并发 worker 数量 | CPU 核心数 * 2 |
| `-recursive` | 是否递归遍历子目录 | true |
| `-refresh` | 强制刷新缓存 | false |
| `-cache` | 缓存文件路径 | 当前工作目录下的.goimg_cache.bin |
| `-list_cache` | 在结束后将缓存内容以 CSV 格式输出到控制台 | false |
| `-md5` | 计算并输出图片文件的 MD5 值 | false |

### 示例

```bash
# 扫描目录并输出 JSON 到控制台
goimg.exe -dir ./images

# 扫描目录并输出 CSV 到文件
goimg.exe -dir ./images -format csv -output result.csv

# 扫描目录，使用缓存，添加路径前缀
goimg.exe -dir ./images -base /static/images -output result.json

# 强制刷新缓存
goimg.exe -dir ./images -refresh

# 指定缓存文件路径
goimg.exe -dir ./images -cache ./data/cache.bin

# 输出缓存内容为 CSV
goimg.exe -dir ./images -list_cache

# 指定 worker 数量
goimg.exe -dir ./images -workers 16

# 计算并输出 MD5 值
goimg.exe -dir ./images -md5

# 计算 MD5 值并输出到 CSV
goimg.exe -dir ./images -md5 -format csv -output result.csv

# 输出缓存内容为 CSV（带 MD5 值）
goimg.exe -dir ./images -md5 -list_cache
```

## 输出格式

### JSON 格式

```json
[
  {
    "path": "images/photo1.png",
    "width": 1920,
    "height": 1080,
    "channels": 4,
    "format": "PNG"
  },
  {
    "path": "images/photo2.jpg",
    "width": 800,
    "height": 600,
    "channels": 3,
    "format": "JPEG"
  }
]
```

### JSON 格式（带 MD5）

```json
[
  {
    "path": "images/photo1.png",
    "width": 1920,
    "height": 1080,
    "channels": 4,
    "format": "PNG",
    "md5": "d41d8cd98f00b204e9800998ecf8427e"
  },
  {
    "path": "images/photo2.jpg",
    "width": 800,
    "height": 600,
    "channels": 3,
    "format": "JPEG",
    "md5": "098f6bcd4621d373cade4e832627b4f6"
  }
]
```

### CSV 格式

```csv
path,width,height,channels,format
images/photo1.png,1920,1080,4,PNG
images/photo2.jpg,800,600,3,JPEG
```

### CSV 格式（带 MD5）

```csv
path,width,height,channels,format,md5
images/photo1.png,1920,1080,4,PNG,d41d8cd98f00b204e9800998ecf8427e
images/photo2.jpg,800,600,3,JPEG,098f6bcd4621d373cade4e832627b4f6
```

### 通道数说明

| 值 | PNG 含义 | JPEG 含义 |
|----|---------|----------|
| 1 | 灰度 | 灰度 |
| 2 | 灰度+Alpha | - |
| 3 | RGB | YCbCr |
| 4 | RGBA | CMYK |

## 缓存机制

- 缓存文件默认存储在当前工作目录下，文件名为 `.goimg_cache.bin`
- 使用 `-cache` 参数可指定自定义缓存文件路径
- 使用 Go 的 `encoding/gob` 二进制格式，性能优于 JSON
- 缓存键为文件相对路径（使用 `/` 风格）
- 缓存验证基于文件大小和修改时间
- 使用 `-refresh` 参数可强制刷新缓存
- 当所有图片都命中缓存（无变更）时，不会修改缓存文件

## 项目结构

```
goimg/
├── cmd/
│   └── goimg/
│       └── main.go          # 程序入口
├── internal/
│   ├── scanner/             # 目录扫描和文件发现
│   ├── decoder/             # 图片尺寸解码器
│   │   ├── png.go           # PNG 尺寸解析
│   │   ├── jpeg.go          # JPG 尺寸解析
│   │   └── decoder.go       # 解码器工厂
│   ├── cache/               # 缓存管理
│   ├── worker/              # 并发 worker pool
│   └── output/              # 输出格式化
│       ├── json.go
│       ├── csv.go
│       └── output.go
├── go.mod
└── README.md
```

## 性能优化

1. **PNG 解析**：只读取前 26 字节（8 字节签名 + 4 字节长度 + 4 字节类型 + 4 字节宽度 + 4 字节高度 + 1 字节位深度 + 1 字节颜色类型）
2. **JPEG 解析**：跳过 APPn 标记（EXIF 等元数据），直接定位 SOF 标记
3. **并发控制**：worker pool 避免大量 goroutine 竞争
4. **缓存加速**：基于 size+mtime 验证，避免重复解析未变化的文件

## 许可证

MIT License
