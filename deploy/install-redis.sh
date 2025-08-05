#!/bin/bash

# Redis安装脚本
set -e

echo "开始安装Redis..."

# 检查系统类型
if [ -f /etc/redhat-release ]; then
    # CentOS/RHEL
    echo "检测到CentOS/RHEL系统"
    
    # 安装EPEL仓库
    sudo yum install -y epel-release
    
    # 安装Redis
    sudo yum install -y redis
    
    # 启动Redis服务
    sudo systemctl enable redis
    sudo systemctl start redis
    
elif [ -f /etc/debian_version ]; then
    # Ubuntu/Debian
    echo "检测到Ubuntu/Debian系统"
    
    # 更新包列表
    sudo apt-get update
    
    # 安装Redis
    sudo apt-get install -y redis-server
    
    # 启动Redis服务
    sudo systemctl enable redis-server
    sudo systemctl start redis-server
    
else
    echo "不支持的系统类型，请手动安装Redis"
    exit 1
fi

# 检查Redis是否启动成功
if systemctl is-active --quiet redis || systemctl is-active --quiet redis-server; then
    echo "✅ Redis安装并启动成功！"
    
    # 测试Redis连接
    if redis-cli ping | grep -q "PONG"; then
        echo "✅ Redis连接测试成功！"
    else
        echo "❌ Redis连接测试失败"
        exit 1
    fi
else
    echo "❌ Redis启动失败"
    exit 1
fi

# 显示Redis状态
echo "Redis状态："
if command -v systemctl &> /dev/null; then
    systemctl status redis 2>/dev/null || systemctl status redis-server 2>/dev/null
fi

echo "Redis安装完成！"
echo "Redis端口: 6379"
echo "配置文件: /etc/redis/redis.conf 或 /etc/redis.conf" 