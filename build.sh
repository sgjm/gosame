#!/bin/bash
# gosame 构建脚本
# 使用 -ldflags="-s -w" 去掉符号表和调试信息以减小可执行文件大小

echo "Building gosame with optimized flags..."

# 检测操作系统
if [[ "$(uname)" == "Darwin" ]]; then
    OUTPUT_NAME="gosame"
else
    OUTPUT_NAME="gosame"
fi

go build -ldflags="-s -w" -o "$OUTPUT_NAME" ./cmd/gosame

if [ $? -eq 0 ]; then
    echo "Build successful!"
    ls -lh "$OUTPUT_NAME"
else
    echo "Build failed!"
    exit 1
fi
