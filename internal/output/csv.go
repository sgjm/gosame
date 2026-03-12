package output

import (
	"encoding/csv"
	"io"
	"sort"
	"strconv"

	"goimg/internal/decoder"
)

// CSVFormatter CSV 格式输出器
type CSVFormatter struct{}

// Format 格式化输出为 CSV
func (f *CSVFormatter) Format(w io.Writer, infos []*decoder.ImageInfo) error {
	writer := csv.NewWriter(w)
	defer writer.Flush()

	// 检查是否有 MD5 数据
	hasMD5 := false
	for _, info := range infos {
		if info.MD5 != "" {
			hasMD5 = true
			break
		}
	}

	// 写入表头
	var header []string
	if hasMD5 {
		header = []string{"path", "width", "height", "channels", "format", "md5"}
	} else {
		header = []string{"path", "width", "height", "channels", "format"}
	}
	if err := writer.Write(header); err != nil {
		return err
	}

	// 按路径排序
	sortedInfos := make([]*decoder.ImageInfo, len(infos))
	copy(sortedInfos, infos)
	sort.Slice(sortedInfos, func(i, j int) bool {
		return sortedInfos[i].Path < sortedInfos[j].Path
	})

	// 写入数据
	for _, info := range sortedInfos {
		var record []string
		if hasMD5 {
			record = []string{
				info.Path,
				strconv.Itoa(info.Width),
				strconv.Itoa(info.Height),
				strconv.Itoa(info.Channels),
				info.Format,
				info.MD5,
			}
		} else {
			record = []string{
				info.Path,
				strconv.Itoa(info.Width),
				strconv.Itoa(info.Height),
				strconv.Itoa(info.Channels),
				info.Format,
			}
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return nil
}
