#!/bin/bash

# AI健康管理系统 - 后端部署脚本
# 作者: AI Assistant
# 用途: 将Go后端项目部署到远程服务器

set -e  # 遇到错误时退出

# 配置变量
SERVER_IP="121.40.185.65"
SERVER_USER="root"  # 根据实际情况修改
REMOTE_APP_DIR="/opt/ai-health"
REMOTE_BINARY_NAME="ai-health-backend"
LOCAL_BINARY_NAME="ai-health-backend-linux"
SERVICE_NAME="ai-health-backend"

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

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

# 检查必要的工具
check_dependencies() {
    log_info "检查部署依赖..."
    
    if ! command -v go &> /dev/null; then
        log_error "Go 未安装或不在 PATH 中"
        exit 1
    fi
    
    if ! command -v ssh &> /dev/null; then
        log_error "SSH 未安装"
        exit 1
    fi
    
    if ! command -v scp &> /dev/null; then
        log_error "SCP 未安装"
        exit 1
    fi
    
    log_success "依赖检查完成"
}

# 测试服务器连接
test_server_connection() {
    log_info "测试服务器连接..."
    
    if ssh -o ConnectTimeout=10 -o BatchMode=yes ${SERVER_USER}@${SERVER_IP} exit; then
        log_success "服务器连接正常"
    else
        log_error "无法连接到服务器 ${SERVER_IP}"
        log_info "请确保:"
        log_info "1. 服务器IP地址正确"
        log_info "2. SSH密钥已配置或可以密码登录"
        log_info "3. 服务器SSH服务正在运行"
        exit 1
    fi
}

# 构建应用
build_app() {
    log_info "开始构建应用..."
    
    cd ../backend
    
    # 清理之前的构建
    if [ -f "${LOCAL_BINARY_NAME}" ]; then
        rm "${LOCAL_BINARY_NAME}"
        log_info "清理旧的构建文件"
    fi
    
    # 设置交叉编译环境变量
    export GOOS=linux
    export GOARCH=amd64
    export CGO_ENABLED=0
    
    # 构建应用
    log_info "构建 Linux 二进制文件..."
    if go build -ldflags="-w -s" -o "${LOCAL_BINARY_NAME}" ./cmd/server; then
        log_success "构建成功: ${LOCAL_BINARY_NAME}"
    else
        log_error "构建失败"
        exit 1
    fi
    
    # 验证构建结果
    if [ ! -f "${LOCAL_BINARY_NAME}" ]; then
        log_error "构建文件不存在"
        exit 1
    fi
    
    log_success "应用构建完成"
    cd ../deploy
}

# 上传文件到服务器
upload_files() {
    log_info "上传文件到服务器..."
    
    # 创建远程目录
    ssh ${SERVER_USER}@${SERVER_IP} "mkdir -p ${REMOTE_APP_DIR}/logs ${REMOTE_APP_DIR}/config"
    
    # 上传二进制文件
    log_info "上传应用程序..."
    scp ../backend/${LOCAL_BINARY_NAME} ${SERVER_USER}@${SERVER_IP}:${REMOTE_APP_DIR}/${REMOTE_BINARY_NAME}
    
    # 上传配置文件模板
    log_info "上传配置文件..."
    scp ../backend/env.example ${SERVER_USER}@${SERVER_IP}:${REMOTE_APP_DIR}/.env.example
    
    # 设置可执行权限
    ssh ${SERVER_USER}@${SERVER_IP} "chmod +x ${REMOTE_APP_DIR}/${REMOTE_BINARY_NAME}"
    
    log_success "文件上传完成"
}

# 设置服务器环境
setup_server_environment() {
    log_info "设置服务器环境..."
    
    # 创建环境变量文件
    ssh ${SERVER_USER}@${SERVER_IP} "cd ${REMOTE_APP_DIR} && cat > .env << 'EOF'
# 数据库配置 - 连接到本地数据库
DB_HOST=$(echo $DB_HOST | cut -d: -f1).1  # Docker网络或实际本机IP
DB_PORT=3306
DB_USER=$DB_USER
DB_PASSWORD=$DB_PASSWORD
DB_NAME=$DB_NAME
DB_CHARSET=utf8mb4

# Redis配置 - 连接到本地Redis
REDIS_HOST=$(echo $REDIS_HOST | cut -d: -f1).1  # Docker网络或实际本机IP
REDIS_PORT=6379
REDIS_PASSWORD=$REDIS_PASSWORD
REDIS_DB=0

# AI服务配置
DASHSCOPE_API_KEY=$DASHSCOPE_API_KEY

# 服务器配置
PORT=8080
GIN_MODE=release
EOF"
    
    log_success "服务器环境配置完成"
}

# 创建systemd服务
create_systemd_service() {
    log_info "创建systemd服务..."
    
    ssh ${SERVER_USER}@${SERVER_IP} "cat > /etc/systemd/system/${SERVICE_NAME}.service << 'EOF'
[Unit]
Description=AI Health Backend Service
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=${REMOTE_APP_DIR}
ExecStart=${REMOTE_APP_DIR}/${REMOTE_BINARY_NAME}
Restart=always
RestartSec=5
Environment=PATH=/usr/local/bin:/usr/bin:/bin
EnvironmentFile=${REMOTE_APP_DIR}/.env

# 日志配置
StandardOutput=append:${REMOTE_APP_DIR}/logs/app.log
StandardError=append:${REMOTE_APP_DIR}/logs/error.log

# 资源限制
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
EOF"
    
    # 重新加载systemd配置
    ssh ${SERVER_USER}@${SERVER_IP} "systemctl daemon-reload"
    
    log_success "systemd服务创建完成"
}

# 启动服务
start_service() {
    log_info "启动应用服务..."
    
    # 停止旧服务（如果存在）
    ssh ${SERVER_USER}@${SERVER_IP} "systemctl stop ${SERVICE_NAME} 2>/dev/null || true"
    
    # 启动新服务
    ssh ${SERVER_USER}@${SERVER_IP} "systemctl start ${SERVICE_NAME}"
    
    # 设置开机自启
    ssh ${SERVER_USER}@${SERVER_IP} "systemctl enable ${SERVICE_NAME}"
    
    # 等待服务启动
    sleep 3
    
    # 检查服务状态
    if ssh ${SERVER_USER}@${SERVER_IP} "systemctl is-active --quiet ${SERVICE_NAME}"; then
        log_success "服务启动成功"
        
        # 显示服务状态
        log_info "服务状态:"
        ssh ${SERVER_USER}@${SERVER_IP} "systemctl status ${SERVICE_NAME} --no-pager -l"
        
        # 测试API
        log_info "测试API连接..."
        sleep 2
        if ssh ${SERVER_USER}@${SERVER_IP} "curl -s http://localhost:8080/ | grep -q 'MyAI Backend API'"; then
            log_success "API测试成功"
            log_success "部署完成! 访问地址: http://${SERVER_IP}:8080"
        else
            log_warning "API测试失败，请检查日志"
        fi
    else
        log_error "服务启动失败"
        log_info "查看错误日志:"
        ssh ${SERVER_USER}@${SERVER_IP} "journalctl -u ${SERVICE_NAME} --no-pager -l"
        exit 1
    fi
}

# 显示部署后的操作指南
show_post_deploy_info() {
    log_info "部署后操作指南:"
    echo "
服务管理命令:
  启动服务: ssh ${SERVER_USER}@${SERVER_IP} 'systemctl start ${SERVICE_NAME}'
  停止服务: ssh ${SERVER_USER}@${SERVER_IP} 'systemctl stop ${SERVICE_NAME}'
  重启服务: ssh ${SERVER_USER}@${SERVER_IP} 'systemctl restart ${SERVICE_NAME}'
  查看状态: ssh ${SERVER_USER}@${SERVER_IP} 'systemctl status ${SERVICE_NAME}'
  查看日志: ssh ${SERVER_USER}@${SERVER_IP} 'journalctl -u ${SERVICE_NAME} -f'

应用日志:
  应用日志: ssh ${SERVER_USER}@${SERVER_IP} 'tail -f ${REMOTE_APP_DIR}/logs/app.log'
  错误日志: ssh ${SERVER_USER}@${SERVER_IP} 'tail -f ${REMOTE_APP_DIR}/logs/error.log'

配置文件: ${REMOTE_APP_DIR}/.env
应用目录: ${REMOTE_APP_DIR}
"
}

# 主函数
main() {
    log_info "开始部署 AI健康管理系统后端..."
    log_info "目标服务器: ${SERVER_IP}"
    
    # 检查环境变量
    if [ -z "$DASHSCOPE_API_KEY" ]; then
        log_error "环境变量 DASHSCOPE_API_KEY 未设置"
        exit 1
    fi
    
    # 获取数据库配置
    if [ -z "$DB_PASSWORD" ]; then
        log_warning "请输入数据库密码:"
        read -s DB_PASSWORD
        export DB_PASSWORD
    fi
    
    if [ -z "$DB_USER" ]; then
        export DB_USER="root"
    fi
    
    if [ -z "$DB_NAME" ]; then
        export DB_NAME="myai_db"
    fi
    
    if [ -z "$DB_HOST" ]; then
        export DB_HOST="localhost"
    fi
    
    if [ -z "$REDIS_HOST" ]; then
        export REDIS_HOST="localhost"
    fi
    
    if [ -z "$REDIS_PASSWORD" ]; then
        export REDIS_PASSWORD=""
    fi
    
    # 执行部署步骤
    check_dependencies
    test_server_connection
    build_app
    upload_files
    setup_server_environment
    create_systemd_service
    start_service
    show_post_deploy_info
    
    log_success "部署完成!"
}

# 如果直接运行此脚本
if [[ "${BASH_SOURCE[0]}" == "${0}" ]]; then
    main "$@"
fi 