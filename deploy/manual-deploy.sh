#!/bin/bash

# 手动部署脚本 - 适用于~/ai-health目录
# 使用预编译的二进制文件完成部署

set -e

# 配置变量
PROJECT_DIR="/opt/ai-health"
SERVICE_NAME="ai-health-backend"
# 获取真实用户的HOME目录（不受sudo影响）
REAL_USER_HOME=$(eval echo ~${SUDO_USER:-$USER})
GIT_WORK_DIR="$REAL_USER_HOME/ai-health"
DASHSCOPE_API_KEY="sk-9b414974b1ad49749671c6b03339558f"

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

log_info() {
    echo -e "${YELLOW}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 检查环境
check_environment() {
    log_info "检查环境..."
    
    # 检查Git工作目录
    if [[ ! -d "$GIT_WORK_DIR" ]]; then
        log_error "Git工作目录不存在: $GIT_WORK_DIR"
        exit 1
    fi
    
    # 检查预编译二进制文件
    if [[ ! -f "$GIT_WORK_DIR/backend/ai-health-backend-linux" ]]; then
        log_error "预编译二进制文件不存在: $GIT_WORK_DIR/backend/ai-health-backend-linux"
        exit 1
    fi
    
    log_success "环境检查通过"
}

# 创建项目目录
create_project_dir() {
    log_info "创建项目目录..."
    
    sudo mkdir -p "$PROJECT_DIR"
    sudo mkdir -p "$PROJECT_DIR/config"
    sudo chown -R $USER:$USER "$PROJECT_DIR"
    
    log_success "项目目录创建完成"
}

# 部署二进制文件
deploy_binary() {
    log_info "部署预编译二进制文件..."
    
    # 复制二进制文件
    cp "$GIT_WORK_DIR/backend/ai-health-backend-linux" "$PROJECT_DIR/$SERVICE_NAME"
    chmod +x "$PROJECT_DIR/$SERVICE_NAME"
    
    log_success "二进制文件部署完成"
}

# 创建配置文件
create_config() {
    log_info "创建配置文件..."
    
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

# 创建systemd服务
create_service() {
    log_info "创建systemd服务..."
    
    sudo tee /etc/systemd/system/$SERVICE_NAME.service > /dev/null << EOF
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
Environment=DASHSCOPE_API_KEY=$DASHSCOPE_API_KEY
EnvironmentFile=$PROJECT_DIR/config/.env

[Install]
WantedBy=multi-user.target
EOF
    
    log_success "systemd服务创建完成"
}

# 启动服务
start_service() {
    log_info "启动服务..."
    
    sudo systemctl daemon-reload
    sudo systemctl enable $SERVICE_NAME
    sudo systemctl restart $SERVICE_NAME
    
    # 等待服务启动
    sleep 5
    
    if sudo systemctl is-active --quiet $SERVICE_NAME; then
        log_success "服务启动成功"
    else
        log_error "服务启动失败"
        sudo systemctl status $SERVICE_NAME
        exit 1
    fi
}

# 健康检查
health_check() {
    log_info "执行健康检查..."
    
    sleep 3
    
    if curl -f -s http://localhost:8080/ > /dev/null 2>&1; then
        log_success "健康检查通过 - 应用运行正常"
    else
        log_error "健康检查失败 - 应用可能有问题"
        log_info "查看应用日志："
        sudo journalctl -u $SERVICE_NAME --no-pager -n 20
    fi
}

# 显示状态
show_status() {
    log_info "部署完成，显示状态信息..."
    
    echo ""
    echo "=== 服务状态 ==="
    sudo systemctl status $SERVICE_NAME --no-pager
    
    echo ""
    echo "=== 端口监听 ==="
    sudo netstat -tlnp | grep :8080 || echo "端口8080未监听"
    
    echo ""
    echo "=== 最近日志 ==="
    sudo journalctl -u $SERVICE_NAME --no-pager -n 10
}

# 主函数
main() {
    echo "=================================="
    echo "🚀 AI Health 手动部署脚本"
    echo "=================================="
    echo ""
    
    check_environment
    create_project_dir
    deploy_binary
    create_config
    create_service
    start_service
    health_check
    show_status
    
    echo ""
    log_success "手动部署完成！"
    echo ""
    echo "📋 接下来的步骤："
    echo "1. 确保MySQL和Redis服务正在运行"
    echo "2. 配置Nginx反向代理（如果需要）"
    echo "3. 配置SSL证书（如果需要）"
    echo "4. 测试应用访问：curl http://localhost:8080/"
}

# 执行主函数
main "$@" 