package decoder

import (
	"fmt"
	"strings"
)

// Decoder 图片解码器接口
type Decoder interface {
	Decode(path string) (*ImageInfo, error)
}

// Factory 解码器工厂
type Factory struct{}

// Decode 根据文件扩展名选择合适的解码器进行解码
func (f *Factory) Decode(path string) (*ImageInfo, error) {
	ext := strings.ToLower(path)
	dotIndex := strings.LastIndex(ext, ".")
	if dotIndex == -1 {
		return nil, fmt.Errorf("无效的文件路径")
	}
	ext = ext[dotIndex:]

	var decoder Decoder
	switch ext {
	case ".png":
		decoder = &PNGDecoder{}
	case ".jpg", ".jpeg":
		decoder = &JPGDecoder{}
	default:
		return nil, fmt.Errorf("不支持的图片格式：%s", ext)
	}

	return decoder.Decode(path)
}
