#!/bin/bash
# goimg 构建脚本
# 使用 -ldflags="-s -w" 去掉符号表和调试信息以减小可执行文件大小

echo "Building goimg with optimized flags..."

# 检测操作系统
if [[ "$(uname)" == "Darwin" ]]; then
    OUTPUT_NAME="goimg"
else
    OUTPUT_NAME="goimg"
fi

go build -ldflags="-s -w" -o "$OUTPUT_NAME" ./cmd/goimg

if [ $? -eq 0 ]; then
    echo "Build successful!"
    ls -lh "$OUTPUT_NAME"
else
    echo "Build failed!"
    exit 1
fi
