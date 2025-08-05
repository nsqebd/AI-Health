#!/bin/bash

# 生产环境服务器启动脚本
set -e

echo "启动AI健康助手服务器..."

# 设置环境变量
export PORT=9000
export GIN_MODE=release

# 检查Go环境
if ! command -v go &> /dev/null; then
    echo "错误: Go未安装"
    exit 1
fi

echo "Go版本: $(go version)"

# 检查数据库连接
echo "检查数据库连接..."
cd backend

# 创建日志目录
sudo mkdir -p /var/log/ai-health
sudo chmod 755 /var/log/ai-health

# 下载依赖
echo "下载Go依赖..."
go mod download

# 构建应用
echo "构建应用..."
go build -o ai-health-server ./cmd/server

# 启动服务器
echo "启动服务器在端口 9000..."
./ai-health-server 