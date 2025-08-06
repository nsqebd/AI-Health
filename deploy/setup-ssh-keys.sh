#!/bin/bash

# SSH密钥配置脚本
SERVER_IP="120.26.3.68"
SERVER_USER="root"

echo "🔑 配置SSH密钥认证"
echo "=================="

# 检查是否已有SSH密钥
if [ -f ~/.ssh/id_rsa.pub ]; then
    echo "✅ 发现现有SSH公钥: ~/.ssh/id_rsa.pub"
    echo "公钥内容:"
    cat ~/.ssh/id_rsa.pub
    echo ""
    
    read -p "是否使用现有公钥？(Y/n): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Nn]$ ]]; then
        echo "请手动配置SSH密钥，或告诉我您的公钥内容"
        exit 0
    fi
else
    echo "❌ 未发现SSH公钥"
    echo "正在生成新的SSH密钥对..."
    ssh-keygen -t rsa -b 4096 -f ~/.ssh/id_rsa -N ""
    echo "✅ SSH密钥生成完成"
fi

echo ""
echo "📋 下一步操作："
echo "1. 将以下公钥添加到服务器 ${SERVER_IP} 的 ~/.ssh/authorized_keys 文件中："
echo ""
cat ~/.ssh/id_rsa.pub
echo ""
echo "2. 在服务器上执行以下命令："
echo "   mkdir -p ~/.ssh"
echo "   echo '$(cat ~/.ssh/id_rsa.pub)' >> ~/.ssh/authorized_keys"
echo "   chmod 700 ~/.ssh"
echo "   chmod 600 ~/.ssh/authorized_keys"
echo ""
echo "3. 配置完成后，运行测试："
echo "   ssh ${SERVER_USER}@${SERVER_IP} 'echo 连接成功'"
echo ""
echo "4. 如果测试成功，就可以运行部署脚本："
echo "   ./deploy/deploy-new-server.sh" 