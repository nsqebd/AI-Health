#!/bin/bash

# 服务器Git配置和代码拉取脚本
# 服务器IP: 120.26.3.68

SERVER_IP="120.26.3.68"
SERVER_USER="root"
GIT_REPO="git@git.17zjh.com:summercamp202507/tianruijie/ai-health.git"
BRANCH="deploy-tools"
PROJECT_DIR="/opt/ai-health-project"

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

# 检查服务器连接
check_connection() {
    log_info "检查服务器连接..."
    if ssh -o ConnectTimeout=10 ${SERVER_USER}@${SERVER_IP} "echo '连接成功'" 2>/dev/null; then
        log_success "服务器连接正常"
    else
        log_error "无法连接到服务器"
        exit 1
    fi
}

# 安装Git
install_git() {
    log_info "安装Git..."
    ssh ${SERVER_USER}@${SERVER_IP} "
        if ! command -v git &> /dev/null; then
            apt-get update
            apt-get install -y git
            echo 'Git安装完成'
        else
            echo 'Git已安装'
        fi
    "
    log_success "Git安装完成"
}

# 配置Git
configure_git() {
    log_info "配置Git..."
    ssh ${SERVER_USER}@${SERVER_IP} "
        # 配置Git用户信息
        git config --global user.name 'Server Deploy'
        git config --global user.email 'deploy@server.local'
        
        # 配置SSH密钥（如果需要）
        if [ ! -f ~/.ssh/id_rsa ]; then
            echo '生成SSH密钥...'
            ssh-keygen -t rsa -b 4096 -f ~/.ssh/id_rsa -N ''
            echo 'SSH公钥:'
            cat ~/.ssh/id_rsa.pub
        else
            echo 'SSH密钥已存在'
        fi
    "
    log_success "Git配置完成"
}

# 拉取代码
clone_repository() {
    log_info "拉取代码仓库..."
    ssh ${SERVER_USER}@${SERVER_IP} "
        # 创建项目目录
        mkdir -p ${PROJECT_DIR}
        cd ${PROJECT_DIR}
        
        # 如果目录已存在，先备份
        if [ -d 'ai-health' ]; then
            echo '备份现有代码...'
            mv ai-health ai-health-backup-\$(date +%Y%m%d_%H%M%S)
        fi
        
        # 克隆仓库
        echo '克隆代码仓库...'
        git clone ${GIT_REPO}
        
        if [ \$? -eq 0 ]; then
            echo '代码仓库克隆成功'
        else
            echo '代码仓库克隆失败，尝试HTTPS方式...'
            git clone https://git.17zjh.com/summercamp202507/tianruijie/ai-health.git
        fi
        
        # 切换到指定分支
        cd ai-health
        git fetch origin
        git checkout ${BRANCH}
        
        echo '当前分支:'
        git branch -v
        
        echo '最新提交:'
        git log --oneline -3
    "
    log_success "代码拉取完成"
}

# 显示SSH公钥
show_ssh_public_key() {
    log_info "显示SSH公钥（需要添加到GitLab）..."
    ssh ${SERVER_USER}@${SERVER_IP} "
        echo '=== SSH公钥 ==='
        cat ~/.ssh/id_rsa.pub
        echo ''
        echo '请将此公钥添加到GitLab的SSH密钥中：'
        echo '1. 登录GitLab'
        echo '2. 进入 Settings > SSH Keys'
        echo '3. 粘贴上述公钥内容'
        echo '4. 点击 Add key'
    "
}

# 验证代码拉取
verify_code() {
    log_info "验证代码拉取..."
    ssh ${SERVER_USER}@${SERVER_IP} "
        cd ${PROJECT_DIR}/ai-health
        
        echo '=== 项目结构 ==='
        ls -la
        
        echo ''
        echo '=== 部署脚本 ==='
        ls -la deploy/
        
        echo ''
        echo '=== 当前分支 ==='
        git branch -v
        
        echo ''
        echo '=== 远程分支 ==='
        git branch -r
    "
    log_success "代码验证完成"
}

# 主函数
main() {
    log_info "开始配置服务器Git环境..."
    
    check_connection
    install_git
    configure_git
    
    log_warning "注意：如果使用SSH方式克隆失败，请先配置SSH密钥"
    show_ssh_public_key
    
    read -p "是否继续拉取代码？(y/N): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        log_info "操作已取消"
        exit 0
    fi
    
    clone_repository
    verify_code
    
    log_success "服务器Git配置和代码拉取完成！"
    log_info "项目目录: ${PROJECT_DIR}/ai-health"
    log_info "分支: ${BRANCH}"
    log_info "下一步: 运行部署脚本"
}

# 运行主函数
main "$@" 