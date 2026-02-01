@echo off
SETLOCAL EnableDelayedExpansion

REM ==========================================
REM DevOpsKit Linux 跨平台打包脚本 (Windows -> Linux)
REM ==========================================

set APP_NAME=DevOpsKit
set VERSION=1.0.0
set OUTPUT_DIR=dist
set BIN_NAME=%APP_NAME%
set PACKAGE_NAME=%APP_NAME%-linux-amd64.tar.gz

echo 🚀 Starting Linux build process...

REM 1. 环境准备
if not exist "%OUTPUT_DIR%" mkdir "%OUTPUT_DIR%"

REM 2. 交叉编译 (Linux amd64)
echo 🔨 Compiling for Linux (amd64)...
set GOOS=linux
set GOARCH=amd64
set CGO_ENABLED=0
go build -o "%OUTPUT_DIR%\%BIN_NAME%" .\cmd\server

if %errorlevel% neq 0 (
    echo ❌ Build failed!
    exit /b 1
)
echo ✅ Backend compilation successful.

REM 3. 打包资源
echo 📦 Packaging assets...

REM 临时构建目录，用于 tar 打包保持结构
set TEMP_BUILD=temp_linux_build
if exist "%TEMP_BUILD%" rd /s /q "%TEMP_BUILD%"
mkdir "%TEMP_BUILD%"

REM 复制必要文件
copy "%OUTPUT_DIR%\%BIN_NAME%" "%TEMP_BUILD%\"
xcopy /e /i /y "web" "%TEMP_BUILD%\web"
xcopy /e /i /y "configs" "%TEMP_BUILD%\configs"
copy "README.md" "%TEMP_BUILD%\"
copy "start.sh" "%TEMP_BUILD%\"

REM 4. 创建压缩包 (使用 Windows 自带的 tar)
echo 🗜️ Creating %PACKAGE_NAME%...
cd "%TEMP_BUILD%"
tar -czf "..\!PACKAGE_NAME!" *
cd ..

if %errorlevel% neq 0 (
    echo ❌ Packaging failed!
    rd /s /q "%TEMP_BUILD%"
    exit /b 1
)

REM 5. 清理
echo 🧹 Cleaning up...
rd /s /q "%TEMP_BUILD%"

echo.
echo ==========================================
echo ✅ Build Complete!
echo 📦 Package: %PACKAGE_NAME%
echo 📍 Location: %cd%\%PACKAGE_NAME%
echo ==========================================

ENDLOCAL
pause
