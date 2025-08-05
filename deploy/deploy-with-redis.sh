#!/bin/bash

# 包含Redis的部署脚本
set -e

echo "开始部署AI健康助手（包含Redis）..."

# 检查Docker是否安装
if ! command -v docker &> /dev/null; then
    echo "错误: Docker未安装"
    exit 1
fi

if ! command -v docker-compose &> /dev/null; then
    echo "错误: Docker Compose未安装"
    exit 1
fi

# 创建必要的目录
echo "创建必要的目录..."
sudo mkdir -p /var/log/ai-health
sudo mkdir -p /var/log/nginx
sudo chmod 755 /var/log/ai-health
sudo chmod 755 /var/log/nginx

# 检查SSL证书
if [ ! -f "./ssl/cert.pem" ] || [ ! -f "./ssl/key.pem" ]; then
    echo "警告: SSL证书文件不存在，请确保以下文件存在："
    echo "  - ./ssl/cert.pem"
    echo "  - ./ssl/key.pem"
    echo "如果没有SSL证书，请联系运维获取或使用自签名证书"
    
    # 创建自签名证书（仅用于测试）
    if [ ! -d "./ssl" ]; then
        mkdir -p ssl
    fi
    
    if [ ! -f "./ssl/cert.pem" ]; then
        echo "生成自签名SSL证书..."
        openssl req -x509 -nodes -days 365 -newkey rsa:2048 \
            -keyout ssl/key.pem -out ssl/cert.pem \
            -subj "/C=CN/ST=Beijing/L=Beijing/O=AIHealth/CN=libiyi-sc.wepie.com"
    fi
fi

# 停止现有容器
echo "停止现有容器..."
docker-compose -f docker-compose-with-redis.yml down

# 构建并启动服务
echo "构建并启动服务..."
docker-compose -f docker-compose-with-redis.yml up -d --build

# 等待服务启动
echo "等待服务启动..."
sleep 15

# 检查服务状态
echo "检查服务状态..."
docker-compose -f docker-compose-with-redis.yml ps

# 检查Redis连接
echo "检查Redis连接..."
if docker exec ai-health-redis redis-cli ping | grep -q "PONG"; then
    echo "✅ Redis启动成功！"
else
    echo "❌ Redis启动失败，请检查日志"
    docker-compose -f docker-compose-with-redis.yml logs redis
    exit 1
fi

# 检查应用健康状态
echo "检查应用健康状态..."
if curl -f http://localhost:9000/api/v1/health; then
    echo "✅ 应用启动成功！"
else
    echo "❌ 应用启动失败，请检查日志"
    docker-compose -f docker-compose-with-redis.yml logs ai-health-backend
    exit 1
fi

echo "部署完成！"
echo "访问地址: https://libiyi-sc.wepie.com"
echo "API地址: https://libiyi-sc.wepie.com/api/v1"
echo "健康检查: https://libiyi-sc.wepie.com/api/v1/health"
echo "Redis端口: 6379"

# 显示日志
echo "显示服务日志..."
docker-compose -f docker-compose-with-redis.yml logs --tail=20 