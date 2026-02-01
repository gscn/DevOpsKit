#!/bin/bash
# DevOpsKit 启动脚本（Linux/Mac）

echo "🚀 Starting DevOpsKit..."

# 检查 Go 环境
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21+"
    exit 1
fi

# 检查配置文件
if [ ! -f "configs/config.yaml" ]; then
    echo "❌ Config file not found: configs/config.yaml"
    exit 1
fi

# 下载依赖
echo "📦 Downloading dependencies..."
go mod download

# 编译
echo "🔨 Building..."
go build -o DevOpsKit ./cmd/server

if [ $? -ne 0 ]; then
    echo "❌ Build failed"
    exit 1
fi

# 运行
echo "✅ Build successful"
echo "🌐 Starting server on http://localhost:8080"
echo "📚 Swagger UI: http://localhost:8080/swagger/index.html"
echo ""
./DevOpsKit
