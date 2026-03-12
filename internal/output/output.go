package output

import (
	"fmt"
	"io"
	"strings"

	"goimg/internal/decoder"
)

// Formatter 输出格式化器接口
type Formatter interface {
	Format(w io.Writer, infos []*decoder.ImageInfo) error
}

// Factory 格式化器工厂
type Factory struct{}

// Create 根据格式名称创建格式化器
func (f *Factory) Create(format string) (Formatter, error) {
	switch strings.ToLower(format) {
	case "json":
		return &JSONFormatter{}, nil
	case "csv":
		return &CSVFormatter{}, nil
	default:
		return nil, fmt.Errorf("不支持的输出格式：%s", format)
	}
}
