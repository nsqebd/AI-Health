#!/bin/bash

echo "🔍 快速服务器环境检查"
echo "======================"

# 系统信息
echo "📊 系统信息:"
uname -a
echo ""

# 内存和磁盘
echo "💾 内存和磁盘:"
free -h
echo ""
df -h | head -5
echo ""

# 包管理器
echo "📦 包管理器:"
if command -v apt-get &> /dev/null; then
    echo "✅ 使用 apt-get (Ubuntu/Debian)"
elif command -v yum &> /dev/null; then
    echo "✅ 使用 yum (CentOS/RHEL)"
else
    echo "❓ 未知包管理器"
fi
echo ""

# 已安装的软件
echo "🔧 已安装的软件:"
which docker || echo "Docker: 未安装"
which mysql || echo "MySQL: 未安装"
which redis-server || echo "Redis: 未安装"
which nginx || echo "Nginx: 未安装"
echo ""

# 端口占用
echo "🌐 端口占用:"
netstat -tlnp | grep -E ':(22|80|443|9000|3306|6379)' || echo "相关端口未占用"
echo ""

# 防火墙状态
echo "🔥 防火墙状态:"
if command -v ufw &> /dev/null; then
    ufw status
elif command -v firewall-cmd &> /dev/null; then
    firewall-cmd --list-all
else
    echo "未检测到防火墙"
fi
echo ""

echo "✅ 检查完成！"
echo ""
echo "📋 下一步操作建议："
echo "1. 如果系统是Ubuntu/Debian，运行: apt-get update"
echo "2. 如果系统是CentOS/RHEL，运行: yum update -y"
echo "3. 确保端口9000、3306、6379在防火墙中开放"
echo "4. 准备好后，在本地运行: ./deploy/deploy-new-server.sh" 