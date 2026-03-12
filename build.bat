@echo off
REM gosame 构建脚本
REM 使用 -ldflags="-s -w" 去掉符号表和调试信息以减小可执行文件大小

echo Building gosame.exe with optimized flags...

go build -ldflags="-s -w" -o gosame.exe ./cmd/gosame

if %ERRORLEVEL% EQU 0 (
    echo Build successful!
    for %%A in (gosame.exe) do echo File size: %%~zA bytes
) else (
    echo Build failed!
    exit /b %ERRORLEVEL%
)
