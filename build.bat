@echo off
REM goimg 构建脚本
REM 使用 -ldflags="-s -w" 去掉符号表和调试信息以减小可执行文件大小

echo Building goimg.exe with optimized flags...

go build -ldflags="-s -w" -o goimg.exe ./cmd/goimg

if %ERRORLEVEL% EQU 0 (
    echo Build successful!
    for %%A in (goimg.exe) do echo File size: %%~zA bytes
) else (
    echo Build failed!
    exit /b %ERRORLEVEL%
)
