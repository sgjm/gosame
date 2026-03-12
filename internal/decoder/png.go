package decoder

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

// PNGDecoder PNG 图片解码器
type PNGDecoder struct{}

// Decode 解析 PNG 文件，只读取文件头部 IHDR 块获取尺寸和通道数
// PNG 文件结构:
// - 字节 0-7: PNG 签名 (8 字节)
// - 字节 8-11: IHDR 块长度 (4 字节，值为 13)
// - 字节 12-15: 块类型 "IHDR" (4 字节)
// - 字节 16-19: 宽度 (4 字节，大端)
// - 字节 20-23: 高度 (4 字节，大端)
// - 字节 24: 位深度 (1 字节)
// - 字节 25: 颜色类型 (1 字节，决定通道数)
func (d *PNGDecoder) Decode(path string) (*ImageInfo, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	// 只需读取前 26 字节即可获取宽高和颜色类型
	buf := make([]byte, 26)
	n, err := io.ReadFull(f, buf)
	if err != nil {
		return nil, fmt.Errorf("读取 PNG 文件头部失败：%w", err)
	}
	if n < 26 {
		return nil, fmt.Errorf("PNG 文件过小，不是有效的 PNG 文件")
	}

	// 验证 PNG 签名
	pngSignature := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}
	for i := 0; i < 8; i++ {
		if buf[i] != pngSignature[i] {
			return nil, fmt.Errorf("不是有效的 PNG 文件")
		}
	}

	// 验证 IHDR 块
	// 字节 8-11: IHDR 长度 (应该是 13)
	chunkLen := binary.BigEndian.Uint32(buf[8:12])
	if chunkLen != 13 {
		return nil, fmt.Errorf("IHDR 块长度错误：%d", chunkLen)
	}

	// 字节 12-15: 块类型 (应该是 "IHDR")
	chunkType := string(buf[12:16])
	if chunkType != "IHDR" {
		return nil, fmt.Errorf("找不到 IHDR 块")
	}

	// 解析宽度和高度 (字节 16-23)
	width := binary.BigEndian.Uint32(buf[16:20])
	height := binary.BigEndian.Uint32(buf[20:24])

	// 颜色类型在字节 25
	colorType := buf[25]

	// 根据颜色类型确定通道数
	// 0: 灰度 (1 通道)
	// 2: RGB (3 通道)
	// 3: 索引色 (1 通道)
	// 4: 灰度+Alpha (2 通道)
	// 6: RGBA (4 通道)
	var channels int
	switch colorType {
	case 0:
		channels = 1
	case 2:
		channels = 3
	case 3:
		channels = 1
	case 4:
		channels = 2
	case 6:
		channels = 4
	default:
		channels = 0 // 未知颜色类型
	}

	return &ImageInfo{
		Path:     path,
		Width:    int(width),
		Height:   int(height),
		Channels: channels,
		Format:   "PNG",
	}, nil
}
