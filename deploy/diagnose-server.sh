#!/bin/bash

# 服务器诊断脚本
# 服务器IP: 120.26.3.68

SERVER_IP="120.26.3.68"
SERVER_USER="root"

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

echo "🔍 服务器诊断工具"
echo "=================="
echo "服务器IP: ${SERVER_IP}"
echo ""

# 1. 测试基本连接
log_info "1. 测试基本连接..."
if nc -z -w 5 ${SERVER_IP} 22; then
    log_success "SSH端口(22)连接正常"
else
    log_error "SSH端口(22)连接失败"
    echo "可能原因："
    echo "  - 服务器未启动"
    echo "  - 防火墙阻止SSH连接"
    echo "  - SSH服务未运行"
    exit 1
fi

# 2. 测试SSH登录
log_info "2. 测试SSH登录..."
if ssh -o ConnectTimeout=10 -o BatchMode=yes ${SERVER_USER}@${SERVER_IP} "echo 'SSH登录成功'" 2>/dev/null; then
    log_success "SSH登录成功"
else
    log_warning "SSH登录失败，可能需要密码或密钥"
    echo "解决方案："
    echo "  - 配置SSH密钥认证"
    echo "  - 或使用密码登录"
fi

# 3. 检查服务器基本信息
log_info "3. 检查服务器基本信息..."
ssh ${SERVER_USER}@${SERVER_IP} "
    echo '=== 系统信息 ==='
    uname -a
    echo ''
    echo '=== CPU信息 ==='
    nproc
    echo ''
    echo '=== 内存信息 ==='
    free -h
    echo ''
    echo '=== 磁盘空间 ==='
    df -h
    echo ''
    echo '=== 网络接口 ==='
    ip addr show | grep -E 'inet.*scope global'
" 2>/dev/null || log_warning "无法获取服务器信息"

# 4. 检查已安装的软件
log_info "4. 检查已安装的软件..."
ssh ${SERVER_USER}@${SERVER_IP} "
    echo '=== 包管理器 ==='
    if command -v apt-get &> /dev/null; then
        echo '使用 apt-get (Ubuntu/Debian)'
    elif command -v yum &> /dev/null; then
        echo '使用 yum (CentOS/RHEL)'
    else
        echo '未知包管理器'
    fi
    echo ''
    echo '=== 已安装的软件 ==='
    which docker || echo 'Docker: 未安装'
    which mysql || echo 'MySQL: 未安装'
    which redis-server || echo 'Redis: 未安装'
    which nginx || echo 'Nginx: 未安装'
    echo ''
    echo '=== 服务状态 ==='
    systemctl is-active sshd || echo 'SSH: 未运行'
    systemctl is-active mysql || echo 'MySQL: 未运行'
    systemctl is-active redis || echo 'Redis: 未运行'
" 2>/dev/null || log_warning "无法检查软件状态"

# 5. 检查端口占用
log_info "5. 检查端口占用..."
ssh ${SERVER_USER}@${SERVER_IP} "
    echo '=== 端口占用情况 ==='
    netstat -tlnp | grep -E ':(22|80|443|8080|3306|6379)' || echo '相关端口未占用'
" 2>/dev/null || log_warning "无法检查端口占用"

# 6. 检查防火墙
log_info "6. 检查防火墙状态..."
ssh ${SERVER_USER}@${SERVER_IP} "
    echo '=== 防火墙状态 ==='
    if command -v ufw &> /dev/null; then
        ufw status
    elif command -v firewall-cmd &> /dev/null; then
        firewall-cmd --list-all
    else
        echo '未检测到防火墙'
    fi
" 2>/dev/null || log_warning "无法检查防火墙状态"

echo ""
echo "📋 诊断总结"
echo "=========="
echo "如果以上检查都通过，您可以："
echo "1. 运行 ./deploy/deploy-new-server.sh 进行部署"
echo "2. 或者告诉我具体遇到的问题，我可以帮您解决"
echo ""
echo "常见问题解决方案："
echo "🔧 SSH连接问题："
echo "   - 确保服务器SSH服务运行"
echo "   - 检查防火墙设置"
echo "   - 配置SSH密钥认证"
echo ""
echo "🔧 权限问题："
echo "   - 确保有root或sudo权限"
echo "   - 检查文件系统权限"
echo ""
echo "🔧 网络问题："
echo "   - 检查云服务器安全组设置"
echo "   - 确保端口8080、3306、6379开放" 