#!/bin/bash

# Webhook自动部署脚本
# 当GitLab推送代码时自动触发

set -e

# 配置变量
PROJECT_DIR="/opt/ai-health"
SERVICE_NAME="ai-health-backend"
GIT_WORK_DIR="$HOME/ai-health"
GIT_BRANCH="master"

# 日志函数
log_info() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] [INFO] $1"
}

log_success() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] [SUCCESS] $1"
}

log_error() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] [ERROR] $1"
}

# 记录日志
log_deploy() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $1" >> /var/log/webhook-deploy.log
}

# 拉取最新代码
pull_latest_code() {
    log_info "拉取最新代码..."
    log_deploy "开始拉取最新代码"
    
    cd "$GIT_WORK_DIR"
    git fetch origin
    git reset --hard origin/$GIT_BRANCH
    
    log_success "代码更新完成"
    log_deploy "代码更新完成"
}

# 编译应用
build_application() {
    log_info "准备应用二进制文件..."
    log_deploy "开始准备应用二进制文件"
    
    cd "$GIT_WORK_DIR/backend"
    
    # 检查是否有预编译的Linux二进制文件
    if [[ -f "ai-health-backend-linux" ]]; then
        log_info "发现预编译二进制文件，直接使用"
        log_deploy "使用预编译二进制文件"
        
        # 复制预编译的二进制文件
        cp ai-health-backend-linux "$PROJECT_DIR/$SERVICE_NAME"
        chmod +x "$PROJECT_DIR/$SERVICE_NAME"
        
        log_success "预编译二进制文件部署完成"
        log_deploy "预编译二进制文件部署完成"
        return 0
    fi
    
    # 如果没有预编译文件，则进行编译
    log_info "未找到预编译文件，开始编译..."
    log_deploy "开始编译应用"
    
    # 设置Go环境
    export GOROOT=/usr/local/go
    export GOPATH=$HOME/go
    export PATH=$GOROOT/bin:$GOPATH/bin:$PATH
    export GOPROXY=https://goproxy.cn,direct
    export GOSUMDB=sum.golang.google.cn
    
    # 编译（增加超时和错误处理）
    timeout 300 go mod download || {
        log_error "Go模块下载超时"
        log_deploy "Go模块下载超时"
        return 1
    }
    
    timeout 180 go build -o "$PROJECT_DIR/$SERVICE_NAME" ./cmd/server/ || {
        log_error "Go编译失败或超时"
        log_deploy "Go编译失败或超时"
        return 1
    }
    
    log_success "应用编译完成"
    log_deploy "应用编译完成"
}

# 重启服务
restart_service() {
    log_info "重启服务..."
    log_deploy "开始重启服务"
    
    systemctl restart $SERVICE_NAME
    
    # 等待服务启动
    sleep 5
    
    if systemctl is-active --quiet $SERVICE_NAME; then
        log_success "服务重启成功"
        log_deploy "服务重启成功"
    else
        log_error "服务重启失败"
        log_deploy "服务重启失败"
        return 1
    fi
}

# 健康检查
health_check() {
    log_info "执行健康检查..."
    
    sleep 3
    
    if curl -f -s http://localhost:8080/ > /dev/null; then
        log_success "健康检查通过"
        log_deploy "健康检查通过"
        return 0
    else
        log_error "健康检查失败"
        log_deploy "健康检查失败"
        return 1
    fi
}

# 主函数
main() {
    log_deploy "=== 开始自动部署 ==="
    
    # 检查Git工作目录
    if [[ ! -d "$GIT_WORK_DIR" ]]; then
        log_error "Git工作目录不存在: $GIT_WORK_DIR"
        log_deploy "Git工作目录不存在"
        exit 1
    fi
    
    # 执行部署流程
    pull_latest_code
    build_application
    restart_service
    
    # 健康检查
    if health_check; then
        log_success "自动部署完成"
        log_deploy "自动部署完成"
    else
        log_error "自动部署失败"
        log_deploy "自动部署失败"
        exit 1
    fi
}

# 执行主函数
main "$@" 