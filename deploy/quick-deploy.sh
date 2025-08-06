#!/bin/bash

# AI健康管理系统 - 快速部署脚本
# 用途: 快速重新部署应用（假设环境已配置）

set -e

# 配置变量
SERVER_IP="121.40.185.65"
SERVER_USER="root"
REMOTE_APP_DIR="/opt/ai-health"
REMOTE_BINARY_NAME="ai-health-backend"
LOCAL_BINARY_NAME="ai-health-backend-linux"
SERVICE_NAME="ai-health-backend"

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

# 快速构建
quick_build() {
    log_info "快速构建应用..."
    
    cd ../backend
    
    # 清理旧文件
    rm -f "${LOCAL_BINARY_NAME}"
    
    # 交叉编译
    GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-w -s" -o "${LOCAL_BINARY_NAME}" ./cmd/server
    
    if [ -f "${LOCAL_BINARY_NAME}" ]; then
        log_success "构建完成: ${LOCAL_BINARY_NAME}"
    else
        log_error "构建失败"
        exit 1
    fi
    
    cd ../deploy
}

# 快速上传并重启
quick_deploy() {
    log_info "上传并重启服务..."
    
    # 停止服务
    ssh ${SERVER_USER}@${SERVER_IP} "systemctl stop ${SERVICE_NAME}" || true
    
    # 上传新的二进制文件
    scp ../backend/${LOCAL_BINARY_NAME} ${SERVER_USER}@${SERVER_IP}:${REMOTE_APP_DIR}/${REMOTE_BINARY_NAME}
    
    # 设置权限
    ssh ${SERVER_USER}@${SERVER_IP} "chmod +x ${REMOTE_APP_DIR}/${REMOTE_BINARY_NAME}"
    
    # 启动服务
    ssh ${SERVER_USER}@${SERVER_IP} "systemctl start ${SERVICE_NAME}"
    
    # 等待启动
    sleep 3
    
    # 检查状态
    if ssh ${SERVER_USER}@${SERVER_IP} "systemctl is-active --quiet ${SERVICE_NAME}"; then
        log_success "服务重启成功"
        
        # 测试API
        sleep 2
        if ssh ${SERVER_USER}@${SERVER_IP} "curl -s http://localhost:8080/ | grep -q 'MyAI Backend API'"; then
            log_success "API测试成功"
            log_success "快速部署完成! 访问地址: http://${SERVER_IP}:8080"
        else
            log_warning "API测试失败，请检查日志"
        fi
    else
        log_error "服务启动失败"
        ssh ${SERVER_USER}@${SERVER_IP} "journalctl -u ${SERVICE_NAME} --no-pager -l"
        exit 1
    fi
}

# 显示服务状态
show_status() {
    log_info "服务状态:"
    ssh ${SERVER_USER}@${SERVER_IP} "systemctl status ${SERVICE_NAME} --no-pager -l"
}

# 主函数
main() {
    log_info "开始快速部署..."
    
    quick_build
    quick_deploy
    show_status
    
    log_success "快速部署完成!"
}

# 如果直接运行此脚本
if [[ "${BASH_SOURCE[0]}" == "${0}" ]]; then
    main "$@"
fi 