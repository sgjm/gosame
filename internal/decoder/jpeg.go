package decoder

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

// JPGDecoder JPG 图片解码器
type JPGDecoder struct{}

// Decode 解析 JPG 文件，只读取 SOF 标记获取尺寸和通道数
// JPG 文件结构:
// - SOI (0xFFD8): 开始标记
// - APPn (0xFFE0-0xFFEF): 应用标记 (EXIF 等元数据)
// - SOF (0xFFC0-0xFFC3, 0xFFC5-0xFFC7): 帧开始标记，包含尺寸信息
func (d *JPGDecoder) Decode(path string) (*ImageInfo, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	reader := bufio.NewReader(f)

	// 读取 SOI 标记 (应该是 0xFFD8)
	soi, err := reader.ReadBytes(0xFF)
	if err != nil || len(soi) == 0 {
		return nil, fmt.Errorf("读取 SOI 标记失败")
	}

	b, err := reader.ReadByte()
	if err != nil {
		return nil, fmt.Errorf("读取 SOI 标记失败")
	}
	if b != 0xD8 {
		return nil, fmt.Errorf("不是有效的 JPG 文件")
	}

	// 遍历标记直到找到 SOF
	for {
		// 读取标记前缀 0xFF
		prefix, err := reader.ReadByte()
		if err != nil {
			return nil, fmt.Errorf("读取标记失败：%w", err)
		}

		// 跳过填充字节
		for prefix == 0xFF {
			prefix, err = reader.ReadByte()
			if err != nil {
				return nil, fmt.Errorf("读取标记失败：%w", err)
			}
		}

		marker := prefix

		// 检查是否是 SOF 标记
		// SOF0 (0xC0), SOF1 (0xC1), SOF2 (0xC2), SOF3 (0xC3)
		// SOF5 (0xC5), SOF6 (0xC6), SOF7 (0xC7)
		isSOF := (marker >= 0xC0 && marker <= 0xC3) || (marker >= 0xC5 && marker <= 0xC7)

		if isSOF {
			// 读取 SOF 数据
			// 2 字节：数据长度
			// 1 字节：精度
			// 2 字节：高度
			// 2 字节：宽度
			// 1 字节：分量数 (通道数)
			dataLenBuf := make([]byte, 2)
			_, err = io.ReadFull(reader, dataLenBuf)
			if err != nil {
				return nil, fmt.Errorf("读取 SOF 数据长度失败：%w", err)
			}
			_ = binary.BigEndian.Uint16(dataLenBuf) // 数据长度，暂时不用

			precision, err := reader.ReadByte()
			if err != nil {
				return nil, fmt.Errorf("读取精度失败：%w", err)
			}
			_ = precision // 精度，暂时不用

			heightBuf := make([]byte, 2)
			_, err = io.ReadFull(reader, heightBuf)
			if err != nil {
				return nil, fmt.Errorf("读取高度失败：%w", err)
			}
			height := binary.BigEndian.Uint16(heightBuf)

			widthBuf := make([]byte, 2)
			_, err = io.ReadFull(reader, widthBuf)
			if err != nil {
				return nil, fmt.Errorf("读取宽度失败：%w", err)
			}
			width := binary.BigEndian.Uint16(widthBuf)

			channels, err := reader.ReadByte()
			if err != nil {
				return nil, fmt.Errorf("读取通道数失败：%w", err)
			}

			return &ImageInfo{
				Path:     path,
				Width:    int(width),
				Height:   int(height),
				Channels: int(channels),
				Format:   "JPEG",
			}, nil
		}

		// 不是 SOF 标记，跳过这个块
		// 读取块长度 (2 字节)
		lenBuf := make([]byte, 2)
		_, err = io.ReadFull(reader, lenBuf)
		if err != nil {
			return nil, fmt.Errorf("读取块长度失败：%w", err)
		}
		blockLen := binary.BigEndian.Uint16(lenBuf)

		// 跳过块数据 (长度 - 2，因为长度包含自身)
		skipLen := int(blockLen) - 2
		if skipLen > 0 {
			_, err = io.CopyN(io.Discard, reader, int64(skipLen))
			if err != nil {
				return nil, fmt.Errorf("跳过块数据失败：%w", err)
			}
		}

		// 如果是 EOI (End of Image)，退出
		if marker == 0xD9 {
			return nil, fmt.Errorf("未找到 SOF 标记，文件可能损坏")
		}
	}
}
