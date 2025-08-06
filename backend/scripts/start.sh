#!/bin/bash

echo "🚀 启动 MyAI Backend 服务..."

# 检查MySQL是否运行
if ! command -v mysql &> /dev/null; then
    echo "⚠️  MySQL客户端未安装，请确保MySQL服务正在运行"
else
    echo "✅ MySQL客户端已安装"
fi

# 检查Redis是否运行
if ! command -v redis-cli &> /dev/null; then
    echo "⚠️  Redis客户端未安装，请确保Redis服务正在运行"
else
    echo "✅ Redis客户端已安装"
fi

# 检查.env文件
if [ ! -f .env ]; then
    echo "📝 创建.env文件..."
    cp env.example .env
    echo "⚠️  请编辑.env文件，配置数据库和Redis连接信息"
fi

# 检查DASHSCOPE_API_KEY环境变量
if [ -z "$DASHSCOPE_API_KEY" ]; then
    echo "⚠️  DASHSCOPE_API_KEY环境变量未设置"
    echo "   请在.env文件中设置DASHSCOPE_API_KEY，或设置系统环境变量"
else
    echo "✅ DASHSCOPE_API_KEY已配置"
fi

# 安装依赖
echo "📦 安装Go依赖..."
go mod tidy

# 编译项目
# 停止旧进程
pkill -f "go run cmd/server/main.go"


lsof -i :9000 | awk 'NR>1 {print $2}' | xargs kill -9

echo "🔨 编译项目..."

go build -o server cmd/server/main.go

go run cmd/server/main.go
# 检查编译是否成功
if [ $? -eq 0 ]; then
    echo "✅ 编译成功"
    echo "🚀 启动服务器..."
    ./server
else
    echo "❌ 编译失败"
    exit 1
fi 