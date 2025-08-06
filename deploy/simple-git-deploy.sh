#!/bin/bash

# 简化Git部署脚本
# 只需要配置Git仓库地址即可

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 配置变量
PROJECT_DIR="/opt/ai-health"
SERVICE_NAME="ai-health-backend"
DOMAIN="libiyi-sc.wepie.com"

# Git配置 - 请修改为您的GitLab仓库地址
GIT_REPO="git@git.17zjh.com:summercamp202507/tianruijie/ai-health.git"
GIT_BRANCH="master"
GIT_WORK_DIR="$HOME/ai-health"

# 日志函数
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

# 检查是否为root用户
check_root() {
    if [[ $EUID -ne 0 ]]; then
        log_error "此脚本需要root权限运行"
        exit 1
    fi
}

# 停止现有服务
stop_service() {
    log_info "停止现有服务..."
    if systemctl is-active --quiet $SERVICE_NAME; then
        systemctl stop $SERVICE_NAME
        log_success "服务已停止"
    fi
}

# 备份现有项目
backup_project() {
    if [[ -d "$PROJECT_DIR" ]] && [[ "$(ls -A $PROJECT_DIR)" ]]; then
        log_info "备份现有项目..."
        local backup_name="backup_$(date +%Y%m%d_%H%M%S)"
        local backup_dir="/tmp/$backup_name"
        
        # 备份到临时目录
        cp -r "$PROJECT_DIR" "$backup_dir"
        log_success "项目已备份: $backup_name"
    else
        log_info "项目目录不存在或为空，跳过备份"
    fi
}

# 拉取代码
pull_code() {
    log_info "从GitLab拉取代码..."
    
    if [[ -d "$GIT_WORK_DIR" ]]; then
        # 更新现有代码
        cd "$GIT_WORK_DIR"
        git fetch origin
        git reset --hard origin/$GIT_BRANCH
        log_success "代码已更新"
    else
        # 克隆新代码
        cd "$HOME"
        git clone -b $GIT_BRANCH $GIT_REPO ai-health
        log_success "代码已克隆到 $GIT_WORK_DIR"
    fi
    
    # 确保代码存在
    if [[ ! -d "$GIT_WORK_DIR" ]]; then
        log_error "代码拉取失败"
        exit 1
    fi
}

# 编译应用
build_app() {
    log_info "编译Go应用..."
    
    cd "$GIT_WORK_DIR/backend"
    
    # 设置Go环境
    export GOROOT=/usr/local/go
    export GOPATH=$HOME/go
    export PATH=$GOROOT/bin:$GOPATH/bin:$PATH
    
    # 下载依赖并编译
    go mod download
    go build -o "$PROJECT_DIR/$SERVICE_NAME" ./cmd/server/
    
    log_success "应用编译完成"
}

# 创建配置文件
create_config() {
    log_info "创建配置文件..."
    
    mkdir -p "$PROJECT_DIR/config"
    
    cat > "$PROJECT_DIR/config/.env" << EOF
# 数据库配置
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=lby-2002
DB_NAME=myai_db
DB_CHARSET=utf8mb4

# Redis配置
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# AI服务配置
QIANWEN_BASE_URL=https://dashscope.aliyuncs.com/api/v1
QIANWEN_MODEL=qwen-vl-plus

# 服务器配置
PORT=8080
GIN_MODE=release
EOF

    log_success "配置文件创建完成"
}

# 创建服务
create_service() {
    log_info "创建系统服务..."
    
    cat > "/etc/systemd/system/$SERVICE_NAME.service" << EOF
[Unit]
Description=AI Health Backend Service
After=network.target mysql.service redis.service
Wants=mysql.service redis.service

[Service]
Type=simple
User=root
Group=root
WorkingDirectory=$PROJECT_DIR
ExecStart=$PROJECT_DIR/$SERVICE_NAME
Restart=always
RestartSec=5
StandardOutput=journal
StandardError=journal
SyslogIdentifier=$SERVICE_NAME

# 环境变量
Environment=GIN_MODE=release
Environment=DASHSCOPE_API_KEY=\${DASHSCOPE_API_KEY}
EnvironmentFile=$PROJECT_DIR/config/.env

[Install]
WantedBy=multi-user.target
EOF

    systemctl daemon-reload
    log_success "系统服务创建完成"
}

# 启动服务
start_service() {
    log_info "启动服务..."
    
    systemctl enable $SERVICE_NAME
    systemctl start $SERVICE_NAME
    
    sleep 3
    
    if systemctl is-active --quiet $SERVICE_NAME; then
        log_success "服务启动成功"
    else
        log_error "服务启动失败"
        systemctl status $SERVICE_NAME
        exit 1
    fi
}

# 健康检查
health_check() {
    log_info "执行健康检查..."
    
    sleep 2
    
    if curl -f -s http://localhost:8080/ > /dev/null; then
        log_success "健康检查通过"
    else
        log_error "健康检查失败"
        return 1
    fi
}

# 显示部署信息
show_info() {
    echo
    echo "=== 部署完成 ==="
    echo "Git工作目录: $GIT_WORK_DIR"
    echo "项目目录: $PROJECT_DIR"
    echo "服务名称: $SERVICE_NAME"
    echo "访问地址: http://$DOMAIN"
    echo
    echo "=== 管理命令 ==="
    echo "查看状态: systemctl status $SERVICE_NAME"
    echo "查看日志: journalctl -u $SERVICE_NAME -f"
    echo "重启服务: systemctl restart $SERVICE_NAME"
    echo "重新部署: sudo $0"
    echo
}

# 主函数
main() {
    log_info "开始Git部署..."
    
    check_root
    stop_service
    backup_project
    pull_code
    build_app
    create_config
    create_service
    start_service
    
    if health_check; then
        show_info
        log_success "部署完成！"
    else
        log_error "部署失败！"
        exit 1
    fi
}

# 执行主函数
main "$@" 