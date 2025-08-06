#!/bin/bash

echo "🔍 测试MySQL远程连接..."
echo "================================"

# 测试连接信息
SERVER_IP="121.40.185.65"
DB_USER="admin"
DB_PASS="lby-2002"
DB_NAME="myai_db"

echo "📊 服务器信息:"
echo "IP: $SERVER_IP"
echo "用户: $DB_USER"
echo "数据库: $DB_NAME"
echo ""

echo "🔗 测试连接..."
mysql -h $SERVER_IP -u $DB_USER -p$DB_PASS $DB_NAME -e "
SELECT 'MySQL连接成功!' as status;
SELECT VERSION() as mysql_version;
SELECT USER() as current_user;
SELECT DATABASE() as current_database;
SHOW TABLES;
" 2>/dev/null

if [ $? -eq 0 ]; then
    echo ""
    echo "✅ MySQL远程连接测试成功!"
    echo ""
    echo "📝 连接信息:"
    echo "   主机: $SERVER_IP"
    echo "   端口: 3306"
    echo "   用户: $DB_USER"
    echo "   密码: $DB_PASS"
    echo "   数据库: $DB_NAME"
else
    echo ""
    echo "❌ MySQL远程连接失败!"
    echo "请检查:"
    echo "1. 网络连接"
    echo "2. 用户权限"
    echo "3. 防火墙设置"
fi 