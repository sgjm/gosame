// Package output 提供输出格式化功能
package output

import (
	"encoding/json"
	"io"
	"sort"

	"goimg/internal/decoder"
)

// JSONFormatter JSON 格式输出器
type JSONFormatter struct{}

// Format 格式化输出为 JSON
func (f *JSONFormatter) Format(w io.Writer, infos []*decoder.ImageInfo) error {
	// 按路径排序
	sortedInfos := make([]*decoder.ImageInfo, len(infos))
	copy(sortedInfos, infos)
	sort.Slice(sortedInfos, func(i, j int) bool {
		return sortedInfos[i].Path < sortedInfos[j].Path
	})

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(sortedInfos)
}
