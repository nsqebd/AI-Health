#!/bin/bash

# Docker和Docker Compose安装脚本
set -e

echo "开始安装Docker和Docker Compose..."

# 检查系统类型
if [ -f /etc/redhat-release ]; then
    # CentOS/RHEL
    echo "检测到CentOS/RHEL系统"
    SYSTEM_TYPE="centos"
elif [ -f /etc/debian_version ]; then
    # Ubuntu/Debian
    echo "检测到Ubuntu/Debian系统"
    SYSTEM_TYPE="ubuntu"
else
    echo "不支持的系统类型，请手动安装Docker"
    exit 1
fi

# 卸载旧版本Docker
echo "卸载旧版本Docker..."
if command -v docker &> /dev/null; then
    if [ "$SYSTEM_TYPE" = "ubuntu" ]; then
        sudo apt-get remove -y docker docker-engine docker.io containerd runc
    elif [ "$SYSTEM_TYPE" = "centos" ]; then
        sudo yum remove -y docker docker-client docker-client-latest docker-common docker-latest docker-latest-logrotate docker-logrotate docker-engine
    fi
fi

# 安装依赖包
echo "安装依赖包..."
if [ "$SYSTEM_TYPE" = "ubuntu" ]; then
    sudo apt-get update
    sudo apt-get install -y apt-transport-https ca-certificates curl gnupg lsb-release
elif [ "$SYSTEM_TYPE" = "centos" ]; then
    sudo yum install -y yum-utils
fi

# 添加Docker官方GPG密钥
echo "添加Docker官方GPG密钥..."
if [ "$SYSTEM_TYPE" = "ubuntu" ]; then
    curl -fsSL https://download.docker.com/linux/ubuntu/gpg | sudo gpg --dearmor -o /usr/share/keyrings/docker-archive-keyring.gpg
elif [ "$SYSTEM_TYPE" = "centos" ]; then
    sudo yum-config-manager --add-repo https://download.docker.com/linux/centos/docker-ce.repo
fi

# 添加Docker仓库
if [ "$SYSTEM_TYPE" = "ubuntu" ]; then
    echo "deb [arch=$(dpkg --print-architecture) signed-by=/usr/share/keyrings/docker-archive-keyring.gpg] https://download.docker.com/linux/ubuntu $(lsb_release -cs) stable" | sudo tee /etc/apt/sources.list.d/docker.list > /dev/null
fi

# 安装Docker
echo "安装Docker..."
if [ "$SYSTEM_TYPE" = "ubuntu" ]; then
    sudo apt-get update
    sudo apt-get install -y docker-ce docker-ce-cli containerd.io
elif [ "$SYSTEM_TYPE" = "centos" ]; then
    sudo yum install -y docker-ce docker-ce-cli containerd.io
fi

# 启动Docker服务
echo "启动Docker服务..."
sudo systemctl start docker
sudo systemctl enable docker

# 将当前用户添加到docker组
echo "配置用户权限..."
sudo usermod -aG docker $USER

# 安装Docker Compose
echo "安装Docker Compose..."
DOCKER_COMPOSE_VERSION="v2.20.3"
sudo curl -L "https://github.com/docker/compose/releases/download/${DOCKER_COMPOSE_VERSION}/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
sudo chmod +x /usr/local/bin/docker-compose

# 创建软链接（如果需要）
if [ ! -f /usr/bin/docker-compose ]; then
    sudo ln -s /usr/local/bin/docker-compose /usr/bin/docker-compose
fi

# 验证安装
echo "验证Docker安装..."
if docker --version; then
    echo "✅ Docker安装成功！"
else
    echo "❌ Docker安装失败"
    exit 1
fi

echo "验证Docker Compose安装..."
if docker-compose --version; then
    echo "✅ Docker Compose安装成功！"
else
    echo "❌ Docker Compose安装失败"
    exit 1
fi

# 测试Docker
echo "测试Docker..."
if sudo docker run hello-world; then
    echo "✅ Docker测试成功！"
else
    echo "❌ Docker测试失败"
    exit 1
fi

echo "Docker和Docker Compose安装完成！"
echo ""
echo "重要提示："
echo "1. 请重新登录或执行 'newgrp docker' 来应用用户组权限"
echo "2. 或者使用 'sudo docker' 来运行Docker命令"
echo ""
echo "Docker版本: $(docker --version)"
echo "Docker Compose版本: $(docker-compose --version)" 