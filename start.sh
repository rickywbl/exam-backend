#!/bin/bash

# 公考备考 App - 后端启动脚本

echo "🚀 启动公考备考 App 后端服务..."

# 检查 Go 是否安装
if ! command -v go &> /dev/null; then
    echo "❌ Go 未安装，请先安装 Go 1.21+"
    exit 1
fi

# 检查配置文件
if [ ! -f "configs/config.yaml" ]; then
    echo "❌ 配置文件不存在，请创建 configs/config.yaml"
    exit 1
fi

# 安装依赖
echo "📦 安装依赖..."
go mod download

# 构建
echo "🔨 构建项目..."
go build -o bin/server cmd/server/main.go

# 启动服务
echo "✅ 启动服务..."
./bin/server

echo "🎉 服务已启动！访问 http://localhost:8080"
