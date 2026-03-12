# gosame - 文件差异检测工具

一个用 Go 编写的高性能文件差异检测工具，支持递归遍历目录并检测文件变化。

## 特性

- **三级缓存比较策略**：Size → Mtime → MD5，高效检测文件变化
- **最小 IO 操作**：未变化文件不读取内容，仅通过缓存元数据快速判断
- **并发处理**：使用 worker pool 模式，可配置并发数量
- **缓存支持**：使用 gob 二进制格式缓存结果，基于文件大小、修改时间和 MD5 验证
- **文件过滤**：支持 include/exclude 模式，支持 glob 语法和 `**` 通配符
- **差异检测**：支持检测文件新增、修改、删除
- **灵活输出**：支持差异输出、一致性检查、缓存列表导出

## 安装

```bash
# 克隆或下载代码后，编译

# Windows
build.bat
# 或
go build -ldflags="-s -w" -o gosame.exe ./cmd/gosame

# macOS / Linux
chmod +x build.sh
./build.sh
# 或
go build -ldflags="-s -w" -o gosame ./cmd/gosame
```

## 使用方法

```bash
gosame.exe -dir <文件目录> [选项]
```

### 命令行参数

| 参数 | 说明 | 默认值 |
|------|------|--------|
| `-dir` | 文件目录路径（必填） | - |
| `-workers` | 并发 worker 数量 | CPU 核心数 * 2 |
| `-recursive` | 是否递归遍历子目录 | true |
| `-refresh` | 强制刷新缓存（不加载已有缓存） | false |
| `-cache` | 缓存文件路径 | 当前工作目录下的 `.cache.sgc` |
| `-list_cache` | 将缓存内容以 CSV 格式输出到文件 | stdout |
| `-update` | 将变化后的结果写入缓存文件 | false |
| `-include` | 包含的文件模式，逗号分隔，支持 glob 语法 | - |
| `-exclude` | 排除的文件模式，逗号分隔，支持 glob 语法 | - |
| `-diff` | 输出差异结果到标准输出，一行一个文件名（带修改标记） | false |
| `-same` | 只输出一致性检查结果：全一致输出 ok，否则输出 no | false |

### 参数互斥说明

- `-same` 参数不能与 `-diff`、`-update`、`-list_cache` 参数同时使用

### 示例

```bash
# 扫描目录并检测变化
gosame.exe -dir ./images

# 扫描目录，输出差异结果（带 + - * 标记）
gosame.exe -dir ./images -diff

# 只检查一致性，输出 ok 或 no
gosame.exe -dir ./images -same

# 扫描目录并更新缓存
gosame.exe -dir ./images -update

# 强制刷新缓存
gosame.exe -dir ./images -refresh

# 指定缓存文件路径
gosame.exe -dir ./images -cache ./data/cache.sgc

# 输出缓存内容为 CSV
gosame.exe -dir ./images -list_cache

# 输出缓存内容到文件
gosame.exe -dir ./images -list_cache ./cache_export.csv

# 指定 worker 数量
gosame.exe -dir ./images -workers 16

# 只扫描特定类型的文件
gosame.exe -dir ./data -include "*.txt,*.log"

# 排除特定类型的文件
gosame.exe -dir ./data -exclude "*.tmp,*.bak"

# 使用 ** 通配符匹配多级目录
gosame.exe -dir ./project -include "**/*.go"
gosame.exe -dir ./project -exclude "**/vendor/**,*.tmp"
```

### 输出说明

#### 差异输出模式（-diff）

输出带变更标记的文件列表，每行一个：
- `+` 前缀：新增文件
- `*` 前缀：修改文件
- `-` 前缀：删除文件

```
+new_file.txt
*modified_file.txt
-deleted_file.txt
```

#### 一致性检查模式（-same）

- 所有文件与缓存一致：输出 `ok`
- 有任何文件变化：输出 `no`

#### 缓存列表模式（-list_cache）

输出 CSV 格式的缓存内容：
```csv
path,size,mtime,md5
file1.txt,1024,2026-03-12 10:00:00,d41d8cd98f00b204e9800998ecf8427e
file2.txt,2048,2026-03-12 10:00:00,098f6bcd4621d373cade4e832627b4f6
```

## 缓存机制

- 缓存文件默认存储在当前工作目录下，文件名为 `.cache.sgc`
- 使用 Go 的 `encoding/gob` 二进制格式，性能优于 JSON
- 缓存键为文件相对路径（使用 `/` 风格）
- 缓存验证采用三级比较策略：
  1. **Size 比较**：快速排除大小变化的文件
  2. **Mtime 比较**：排除修改时间变化的文件
  3. **MD5 比较**：精确判断文件内容是否变化
- 使用 `-refresh` 参数可强制刷新缓存
- 使用 `-update` 参数可将变化结果写入缓存

## 项目结构

```
gosame/
├── cmd/
│   └── gosame/
│       └── main.go          # 程序入口
├── internal/
│   ├── scanner/             # 目录扫描和文件发现
│   ├── decoder/             # 文件信息定义
│   │   └── types.go         # 数据类型定义
│   ├── cache/               # 缓存管理
│   └── worker/              # 并发 worker pool
├── go.mod
└── README.md
```

## 性能优化

1. **三级缓存比较**：优先使用 Size 和 Mtime 快速判断，避免不必要的 MD5 计算
2. **并发控制**：worker pool 避免大量 goroutine 竞争
3. **缓存加速**：未变化文件不读取内容，直接返回
4. **预编译正则**：glob 模式在初始化时编译，扫描时直接使用

## 许可证

MIT License
