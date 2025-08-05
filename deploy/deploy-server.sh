#!/bin/bash

# 服务器直接部署脚本（包含Redis）
set -e

echo "开始部署AI健康助手到服务器..."

# 检查Go环境
if ! command -v go &> /dev/null; then
    echo "错误: Go未安装"
    exit 1
fi

echo "Go版本: $(go version)"

# 检查Redis
if ! command -v redis-cli &> /dev/null; then
    echo "Redis未安装，正在安装..."
    ./install-redis.sh
fi

# 测试Redis连接
if ! redis-cli ping | grep -q "PONG"; then
    echo "Redis连接失败，请检查Redis服务状态"
    exit 1
fi

echo "✅ Redis连接正常"

# 进入后端目录
cd backend

# 创建日志目录
echo "创建日志目录..."
sudo mkdir -p /var/log/ai-health
sudo chmod 755 /var/log/ai-health

# 复制环境变量配置
echo "配置环境变量..."
cp ../deploy/env.prod .env

# 下载依赖
echo "下载Go依赖..."
go mod download

# 构建应用
echo "构建应用..."
go build -o ai-health-server ./cmd/server

# 创建systemd服务文件
echo "创建systemd服务..."
sudo tee /etc/systemd/system/ai-health.service > /dev/null <<EOF
[Unit]
Description=AI Health Backend Service
After=network.target redis.service

[Service]
Type=simple
User=root
WorkingDirectory=$(pwd)
Environment=PORT=9000
Environment=GIN_MODE=release
ExecStart=$(pwd)/ai-health-server
Restart=always
RestartSec=5
StandardOutput=append:/var/log/ai-health/app.log
StandardError=append:/var/log/ai-health/app.log

[Install]
WantedBy=multi-user.target
EOF

# 重新加载systemd
sudo systemctl daemon-reload

# 启用并启动服务
echo "启动服务..."
sudo systemctl enable ai-health
sudo systemctl start ai-health

# 等待服务启动
echo "等待服务启动..."
sleep 5

# 检查服务状态
echo "检查服务状态..."
if sudo systemctl is-active --quiet ai-health; then
    echo "✅ 服务启动成功！"
else
    echo "❌ 服务启动失败"
    sudo systemctl status ai-health
    exit 1
fi

# 检查端口
echo "检查端口监听..."
if netstat -tlnp | grep -q ":9000"; then
    echo "✅ 端口9000监听正常"
else
    echo "❌ 端口9000未监听"
    exit 1
fi

# 测试API
echo "测试API..."
if curl -f http://localhost:9000/api/v1/health; then
    echo "✅ API测试成功！"
else
    echo "❌ API测试失败"
    exit 1
fi

echo "部署完成！"
echo "服务状态: sudo systemctl status ai-health"
echo "查看日志: sudo journalctl -u ai-health -f"
echo "访问地址: https://libiyi-sc.wepie.com"
echo "API地址: https://libiyi-sc.wepie.com/api/v1"
echo "健康检查: https://libiyi-sc.wepie.com/api/v1/health"

# 显示服务状态
sudo systemctl status ai-health 