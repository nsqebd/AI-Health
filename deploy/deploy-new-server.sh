#!/bin/bash

# 新服务器部署脚本
# 服务器IP: 120.26.3.68

set -e

# 配置信息
SERVER_IP="120.26.3.68"
SERVER_USER="root"
LOCAL_BINARY_NAME="ai-health-backend-linux"
REMOTE_DIR="/opt/ai-health"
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

# 检查依赖
check_dependencies() {
    log_info "检查本地依赖..."
    
    if ! command -v go &> /dev/null; then
        log_error "Go未安装，请先安装Go"
        exit 1
    fi
    
    if ! command -v ssh &> /dev/null; then
        log_error "SSH未安装"
        exit 1
    fi
    
    log_success "本地依赖检查通过"
}

# 测试服务器连接
test_server_connection() {
    log_info "测试服务器连接..."
    
    if ssh -o ConnectTimeout=10 -o BatchMode=yes ${SERVER_USER}@${SERVER_IP} "echo '连接成功'" 2>/dev/null; then
        log_success "服务器连接正常"
    else
        log_error "无法连接到服务器 ${SERVER_IP}"
        log_info "请确保："
        log_info "1. 服务器IP地址正确"
        log_info "2. SSH服务正在运行"
        log_info "3. 防火墙允许SSH连接"
        log_info "4. 您有服务器的SSH访问权限"
        exit 1
    fi
}

# 检查服务器环境
check_server_environment() {
    log_info "检查服务器环境..."
    
    ssh ${SERVER_USER}@${SERVER_IP} "
        echo '=== 系统信息 ==='
        uname -a
        echo ''
        echo '=== 内存信息 ==='
        free -h
        echo ''
        echo '=== 磁盘空间 ==='
        df -h
        echo ''
        echo '=== 已安装的软件 ==='
        which mysql || echo 'MySQL未安装'
        which redis-server || echo 'Redis未安装'
        which docker || echo 'Docker未安装'
        echo ''
        echo '=== 端口占用 ==='
        netstat -tlnp | grep -E ':(80|443|8080|3306|6379)' || echo '相关端口未占用'
    "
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
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=${REMOTE_DIR}
ExecStart=${REMOTE_DIR}/${LOCAL_BINARY_NAME}
Restart=always
RestartSec=5
StandardOutput=append:${REMOTE_DIR}/logs/app.log
StandardError=append:${REMOTE_DIR}/logs/error.log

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

# 安装数据库和Redis
install_dependencies() {
    log_info "安装数据库和Redis..."
    
    ssh ${SERVER_USER}@${SERVER_IP} "
        # 更新包管理器
        if command -v apt-get &> /dev/null; then
            apt-get update
            apt-get install -y mysql-server redis-server
        elif command -v yum &> /dev/null; then
            yum update -y
            yum install -y mysql-server redis
        else
            echo '不支持的包管理器'
            exit 1
        fi
        
        # 启动服务
        systemctl start mysql
        systemctl enable mysql
        systemctl start redis
        systemctl enable redis
        
        echo '数据库和Redis安装完成'
    "
    
    log_success "数据库和Redis安装完成"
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
    if curl -s "http://${SERVER_IP}:8080/api/v1/health" > /dev/null; then
        log_success "服务运行正常！"
        log_info "API地址: http://${SERVER_IP}:8080"
        log_info "健康检查: http://${SERVER_IP}:8080/api/v1/health"
    else
        log_warning "服务可能未正常启动，请检查日志"
        ssh ${SERVER_USER}@${SERVER_IP} "journalctl -u ${SERVICE_NAME} --no-pager -n 20"
    fi
}

# 主函数
main() {
    log_info "开始部署到新服务器 ${SERVER_IP}..."
    
    check_dependencies
    test_server_connection
    check_server_environment
    
    read -p "是否继续部署？(y/N): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        log_info "部署已取消"
        exit 0
    fi
    
    build_application
    upload_files
    setup_server_environment
    
    read -p "是否安装数据库和Redis？(y/N): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        install_dependencies
    fi
    
    start_service
    test_service
    
    log_success "部署完成！"
    log_info "服务器地址: ${SERVER_IP}"
    log_info "应用目录: ${REMOTE_DIR}"
    log_info "服务名称: ${SERVICE_NAME}"
}

# 运行主函数
main "$@" 