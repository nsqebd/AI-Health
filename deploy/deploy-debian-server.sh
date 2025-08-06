#!/bin/bash

# Debian服务器专用部署脚本
# 服务器IP: 120.26.3.68

set -e

# 配置信息
SERVER_IP="120.26.3.68"
SERVER_USER="root"
LOCAL_BINARY_NAME="ai-health-backend-linux"
REMOTE_DIR="/opt/ai-health"
SERVICE_NAME="ai-health-backend"
APP_PORT="8080"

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

# 检查端口占用
check_port_availability() {
    log_info "检查端口 ${APP_PORT} 占用情况..."
    
    if ssh ${SERVER_USER}@${SERVER_IP} "netstat -tlnp | grep :${APP_PORT}" 2>/dev/null; then
        log_warning "端口 ${APP_PORT} 已被占用"
        log_info "正在检查占用进程..."
        ssh ${SERVER_USER}@${SERVER_IP} "netstat -tlnp | grep :${APP_PORT}"
        
        read -p "是否停止占用端口 ${APP_PORT} 的进程？(y/N): " -n 1 -r
        echo
        if [[ $REPLY =~ ^[Yy]$ ]]; then
            ssh ${SERVER_USER}@${SERVER_IP} "pkill -f :${APP_PORT} || echo '无法停止进程'"
            sleep 2
        else
            log_info "请手动释放端口 ${APP_PORT} 后重新运行脚本"
            exit 1
        fi
    else
        log_success "端口 ${APP_PORT} 可用"
    fi
}

# 更新系统
update_system() {
    log_info "更新系统包..."
    ssh ${SERVER_USER}@${SERVER_IP} "
        apt-get update
        apt-get upgrade -y
    "
    log_success "系统更新完成"
}

# 安装依赖
install_dependencies() {
    log_info "安装系统依赖..."
    ssh ${SERVER_USER}@${SERVER_IP} "
        apt-get install -y curl wget git build-essential
    "
    log_success "系统依赖安装完成"
}

# 安装MySQL 8.0
install_mysql() {
    log_info "安装MySQL 8.0..."
    ssh ${SERVER_USER}@${SERVER_IP} "
        # 下载MySQL APT仓库
        wget https://dev.mysql.com/get/mysql-apt-config_0.8.29-1_all.deb
        dpkg -i mysql-apt-config_0.8.29-1_all.deb
        apt-get update
        
        # 安装MySQL
        DEBIAN_FRONTEND=noninteractive apt-get install -y mysql-server
        
        # 启动MySQL
        systemctl start mysql
        systemctl enable mysql
        
        # 设置root密码
        mysql -e \"ALTER USER 'root'@'localhost' IDENTIFIED WITH mysql_native_password BY 'lby-2002';\"
        
        # 创建数据库
        mysql -e \"CREATE DATABASE IF NOT EXISTS myai_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;\"
        
        # 清理安装文件
        rm -f mysql-apt-config_0.8.29-1_all.deb
        
        echo 'MySQL 8.0 安装完成'
    "
    log_success "MySQL 8.0 安装完成"
}

# 安装Redis 7.0
install_redis() {
    log_info "安装Redis 7.0..."
    ssh ${SERVER_USER}@${SERVER_IP} "
        # 安装Redis
        apt-get install -y redis-server
        
        # 配置Redis允许远程连接
        sed -i 's/^bind 127.0.0.1/bind 0.0.0.0/' /etc/redis/redis.conf
        sed -i 's/^protected-mode yes/protected-mode no/' /etc/redis/redis.conf
        
        # 启动Redis
        systemctl start redis-server
        systemctl enable redis-server
        
        echo 'Redis 7.0 安装完成'
    "
    log_success "Redis 7.0 安装完成"
}

# 编译Go应用
build_application() {
    log_info "编译Go应用..."
    
    cd backend
    
    # 设置Go环境变量
    export GOOS=linux
    export GOARCH=amd64
    export CGO_ENABLED=0
    
    # 编译
    go build -o ${LOCAL_BINARY_NAME} ./cmd/server
    
    if [ -f "${LOCAL_BINARY_NAME}" ]; then
        log_success "应用编译成功"
    else
        log_error "应用编译失败"
        exit 1
    fi
    
    cd ..
}

# 上传文件到服务器
upload_files() {
    log_info "上传文件到服务器..."
    
    # 创建远程目录
    ssh ${SERVER_USER}@${SERVER_IP} "mkdir -p ${REMOTE_DIR}"
    
    # 上传二进制文件
    scp backend/${LOCAL_BINARY_NAME} ${SERVER_USER}@${SERVER_IP}:${REMOTE_DIR}/
    
    # 上传环境配置
    scp backend/env.example ${SERVER_USER}@${SERVER_IP}:${REMOTE_DIR}/.env
    
    # 上传数据库初始化脚本
    scp backend/scripts/init_db.sql ${SERVER_USER}@${SERVER_IP}:${REMOTE_DIR}/
    
    log_success "文件上传完成"
}

# 配置服务器环境
setup_server_environment() {
    log_info "配置服务器环境..."
    
    ssh ${SERVER_USER}@${SERVER_IP} "
        cd ${REMOTE_DIR}
        
        # 设置执行权限
        chmod +x ${LOCAL_BINARY_NAME}
        
        # 创建日志目录
        mkdir -p logs
        
        # 创建systemd服务文件
        cat > /etc/systemd/system/${SERVICE_NAME}.service << 'EOF'
[Unit]
Description=AI Health Backend Service
After=network.target mysql.service redis-server.service

[Service]
Type=simple
User=root
WorkingDirectory=${REMOTE_DIR}
ExecStart=${REMOTE_DIR}/${LOCAL_BINARY_NAME}
Restart=always
RestartSec=5
StandardOutput=append:${REMOTE_DIR}/logs/app.log
StandardError=append:${REMOTE_DIR}/logs/error.log
Environment=GIN_MODE=release

[Install]
WantedBy=multi-user.target
EOF

        # 重新加载systemd
        systemctl daemon-reload
        
        # 启用服务
        systemctl enable ${SERVICE_NAME}
        
        echo '服务器环境配置完成'
    "
    
    log_success "服务器环境配置完成"
}

# 初始化数据库
init_database() {
    log_info "初始化数据库..."
    
    ssh ${SERVER_USER}@${SERVER_IP} "
        cd ${REMOTE_DIR}
        
        # 导入数据库结构
        mysql -u root -plby-2002 myai_db < init_db.sql
        
        echo '数据库初始化完成'
    "
    
    log_success "数据库初始化完成"
}

# 启动服务
start_service() {
    log_info "启动应用服务..."
    
    ssh ${SERVER_USER}@${SERVER_IP} "
        systemctl start ${SERVICE_NAME}
        sleep 3
        systemctl status ${SERVICE_NAME} --no-pager
    "
    
    log_success "服务启动完成"
}

# 测试服务
test_service() {
    log_info "测试服务..."
    
    # 等待服务启动
    sleep 5
    
    # 测试健康检查
    if curl -s "http://${SERVER_IP}:${APP_PORT}/api/v1/health" > /dev/null; then
        log_success "服务运行正常！"
        log_info "API地址: http://${SERVER_IP}:${APP_PORT}"
        log_info "健康检查: http://${SERVER_IP}:${APP_PORT}/api/v1/health"
    else
        log_warning "服务可能未正常启动，请检查日志"
        ssh ${SERVER_USER}@${SERVER_IP} "journalctl -u ${SERVICE_NAME} --no-pager -n 20"
    fi
}

# 配置防火墙
configure_firewall() {
    log_info "配置防火墙..."
    
    ssh ${SERVER_USER}@${SERVER_IP} "
        # 安装ufw
        apt-get install -y ufw
        
        # 配置防火墙规则
        ufw allow 22/tcp
        ufw allow 80/tcp
        ufw allow 443/tcp
        ufw allow ${APP_PORT}/tcp
        ufw allow 3306/tcp
        ufw allow 6379/tcp
        
        # 启用防火墙
        ufw --force enable
        
        echo '防火墙配置完成'
    "
    
    log_success "防火墙配置完成"
}

# 主函数
main() {
    log_info "开始部署到Debian服务器 ${SERVER_IP}..."
    
    check_port_availability
    
    read -p "是否继续部署？(y/N): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        log_info "部署已取消"
        exit 0
    fi
    
    update_system
    install_dependencies
    
    read -p "是否安装MySQL和Redis？(y/N): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        install_mysql
        install_redis
    fi
    
    build_application
    upload_files
    setup_server_environment
    init_database
    start_service
    
    read -p "是否配置防火墙？(y/N): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        configure_firewall
    fi
    
    test_service
    
    log_success "部署完成！"
    log_info "服务器地址: ${SERVER_IP}"
    log_info "应用端口: ${APP_PORT}"
    log_info "应用目录: ${REMOTE_DIR}"
    log_info "服务名称: ${SERVICE_NAME}"
    log_info "API地址: http://${SERVER_IP}:${APP_PORT}"
}

# 运行主函数
main "$@" 