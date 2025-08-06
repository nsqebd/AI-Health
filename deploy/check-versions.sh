#!/bin/bash

# 版本检查脚本
SERVER_IP="121.40.185.65"
SERVER_USER="root"

echo "🔍 检查服务器软件版本..."
echo "================================"

echo "📊 MySQL版本:"
ssh ${SERVER_USER}@${SERVER_IP} "mysql --version"

echo ""
echo "📊 Redis版本:"
ssh ${SERVER_USER}@${SERVER_IP} "redis-cli --version"

echo ""
echo "📊 服务状态:"
ssh ${SERVER_USER}@${SERVER_IP} "systemctl is-active mysqld redis ai-health-backend"

echo ""
echo "📊 API测试:"
ssh ${SERVER_USER}@${SERVER_IP} "curl -s http://localhost:8080/ | python -m json.tool 2>/dev/null || curl -s http://localhost:8080/"

echo ""
echo "✅ 版本检查完成!" 