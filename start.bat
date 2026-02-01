@echo off
REM DevOpsKit 启动脚本（Windows）

echo 🚀 Starting DevOpsKit...

REM 检查 Go 环境
where go >nul 2>nul
if %errorlevel% neq 0 (
    echo ❌ Go is not installed. Please install Go 1.21+
    exit /b 1
)

REM 检查配置文件
if not exist "configs\config.yaml" (
    echo ❌ Config file not found: configs\config.yaml
    exit /b 1
)

REM 下载依赖
echo 📦 Downloading dependencies...
go mod download

REM 编译
echo 🔨 Building...
go build -o DevOpsKit.exe .\cmd\server

if %errorlevel% neq 0 (
    echo ❌ Build failed
    exit /b 1
)

REM 运行
echo ✅ Build successful
echo 🌐 Starting server on http://localhost:8080
echo 📚 Swagger UI: http://localhost:8080/swagger/index.html
echo.
DevOpsKit.exe
