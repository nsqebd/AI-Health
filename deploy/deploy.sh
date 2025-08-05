#!/bin/bash

# AI健康后端部署脚本
# 域名: libiyi-sc.wepie.com
# Go版本: 1.24.5

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 配置变量
PROJECT_NAME="ai-health-backend"
PROJECT_DIR="/opt/ai-health"
BACKEND_DIR="$PROJECT_DIR/backend"
SERVICE_NAME="ai-health-backend"
DOMAIN="libiyi-sc.wepie.com"
GO_VERSION="1.24.5"
GO_PATH="/usr/local/go"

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

# 检查Go环境
check_go_environment() {
    log_info "检查Go环境..."
    
    if ! command -v go &> /dev/null; then
        log_error "Go未安装，请先安装Go $GO_VERSION"
        exit 1
    fi
    
    GO_CURRENT_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
    log_info "当前Go版本: $GO_CURRENT_VERSION"
    
    if [[ "$GO_CURRENT_VERSION" != "$GO_VERSION" ]]; then
        log_warning "Go版本不匹配，期望版本: $GO_VERSION，当前版本: $GO_CURRENT_VERSION"
    fi
    
    # 设置Go环境变量
    export GOROOT=$GO_PATH
    export GOPATH=$HOME/go
    export PATH=$GOROOT/bin:$GOPATH/bin:$PATH
    
    log_success "Go环境检查完成"
}

# 检查系统依赖
check_dependencies() {
    log_info "检查系统依赖..."
    
    # 检查必要的系统包
    local packages=("git" "curl" "wget" "unzip" "systemctl")
    
    for package in "${packages[@]}"; do
        if ! command -v $package &> /dev/null; then
            log_error "缺少依赖包: $package"
            exit 1
        fi
    done
    
    log_success "系统依赖检查完成"
}

# 创建项目目录
create_project_dirs() {
    log_info "创建项目目录..."
    
    mkdir -p $PROJECT_DIR
    mkdir -p $PROJECT_DIR/logs
    mkdir -p $PROJECT_DIR/config
    mkdir -p $PROJECT_DIR/backup
    
    log_success "项目目录创建完成"
}

# 备份现有部署
backup_existing() {
    if [[ -d "$BACKEND_DIR" ]]; then
        log_info "备份现有部署..."
        local backup_name="backup_$(date +%Y%m%d_%H%M%S)"
        cp -r $BACKEND_DIR $PROJECT_DIR/backup/$backup_name
        log_success "备份完成: $backup_name"
    fi
}

# 部署代码
deploy_code() {
    log_info "部署后端代码..."
    
    # 复制后端代码
    cp -r ../backend $PROJECT_DIR/
    
    # 设置权限
    chown -R root:root $PROJECT_DIR
    chmod -R 755 $PROJECT_DIR
    
    log_success "代码部署完成"
}

# 创建环境配置文件
create_env_config() {
    log_info "创建环境配置文件..."
    
    cat > $PROJECT_DIR/config/.env << EOF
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

    log_success "环境配置文件创建完成，数据库密码已预设为: lby-2002，AI模型已设置为: qwen-vl-plus"
}

# 编译应用
build_application() {
    log_info "编译Go应用..."
    
    cd $BACKEND_DIR
    
    # 设置Go环境变量
    export GOROOT=$GO_PATH
    export GOPATH=$HOME/go
    export PATH=$GOROOT/bin:$GOPATH/bin:$PATH
    
    # 下载依赖
    go mod download
    
    # 编译应用
    go build -o $PROJECT_DIR/$SERVICE_NAME ./cmd/server/
    
    log_success "应用编译完成"
}

# 创建systemd服务
create_systemd_service() {
    log_info "创建systemd服务..."
    
    cat > /etc/systemd/system/$SERVICE_NAME.service << EOF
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

# 安全设置
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=$PROJECT_DIR/logs

[Install]
WantedBy=multi-user.target
EOF

    # 重新加载systemd配置
    systemctl daemon-reload
    
    log_success "systemd服务创建完成，已配置API密钥环境变量"
}

# 配置Nginx
configure_nginx() {
    log_info "配置Nginx..."
    
    # 检查Nginx是否安装
    if ! command -v nginx &> /dev/null; then
        log_warning "Nginx未安装，跳过Nginx配置"
        return
    fi
    
    cat > /etc/nginx/sites-available/$DOMAIN << EOF
server {
    listen 80;
    server_name $DOMAIN;
    
    # 重定向到HTTPS
    return 301 https://\$server_name\$request_uri;
}

server {
    listen 443 ssl http2;
    server_name $DOMAIN;
    
    # SSL配置（需要手动配置证书）
    # ssl_certificate /path/to/certificate.crt;
    # ssl_certificate_key /path/to/private.key;
    
    # 安全头
    add_header X-Frame-Options DENY;
    add_header X-Content-Type-Options nosniff;
    add_header X-XSS-Protection "1; mode=block";
    
    # 代理配置
    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        
        # 超时设置
        proxy_connect_timeout 60s;
        proxy_send_timeout 60s;
        proxy_read_timeout 60s;
        
        # 缓冲设置
        proxy_buffering on;
        proxy_buffer_size 4k;
        proxy_buffers 8 4k;
    }
    
    # 静态文件缓存
    location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg)$ {
        expires 1y;
        add_header Cache-Control "public, immutable";
    }
    
    # 日志
    access_log /var/log/nginx/$DOMAIN.access.log;
    error_log /var/log/nginx/$DOMAIN.error.log;
}
EOF

    # 启用站点
    ln -sf /etc/nginx/sites-available/$DOMAIN /etc/nginx/sites-enabled/
    
    # 测试Nginx配置
    if nginx -t; then
        systemctl reload nginx
        log_success "Nginx配置完成"
    else
        log_error "Nginx配置测试失败"
        exit 1
    fi
}

# 配置防火墙
configure_firewall() {
    log_info "配置防火墙..."
    
    # 检查防火墙类型
    if command -v ufw &> /dev/null; then
        # Ubuntu/Debian UFW
        ufw allow 22/tcp
        ufw allow 80/tcp
        ufw allow 443/tcp
        ufw --force enable
        log_success "UFW防火墙配置完成"
    elif command -v firewall-cmd &> /dev/null; then
        # CentOS/RHEL firewalld
        firewall-cmd --permanent --add-service=ssh
        firewall-cmd --permanent --add-service=http
        firewall-cmd --permanent --add-service=https
        firewall-cmd --reload
        log_success "firewalld防火墙配置完成"
    else
        log_warning "未检测到支持的防火墙，请手动配置"
    fi
}

# 启动服务
start_services() {
    log_info "启动服务..."
    
    # 启动应用服务
    systemctl enable $SERVICE_NAME
    systemctl start $SERVICE_NAME
    
    # 检查服务状态
    if systemctl is-active --quiet $SERVICE_NAME; then
        log_success "应用服务启动成功"
    else
        log_error "应用服务启动失败"
        systemctl status $SERVICE_NAME
        exit 1
    fi
    
    # 启动Nginx（如果安装了）
    if command -v nginx &> /dev/null; then
        systemctl enable nginx
        systemctl start nginx
        log_success "Nginx服务启动成功"
    fi
}

# 健康检查
health_check() {
    log_info "执行健康检查..."
    
    # 等待服务启动
    sleep 5
    
    # 检查服务状态
    if systemctl is-active --quiet $SERVICE_NAME; then
        log_success "应用服务运行正常"
    else
        log_error "应用服务运行异常"
        return 1
    fi
    
    # 检查端口监听
    if netstat -tlnp | grep -q ":8080 "; then
        log_success "端口8080监听正常"
    else
        log_error "端口8080未监听"
        return 1
    fi
    
    # 测试API接口
    if curl -f -s http://localhost:8080/ > /dev/null; then
        log_success "API接口响应正常"
    else
        log_error "API接口响应异常"
        return 1
    fi
    
    log_success "健康检查通过"
}

# 显示部署信息
show_deployment_info() {
    log_info "部署完成！"
    echo
    echo "=== 部署信息 ==="
    echo "项目名称: $PROJECT_NAME"
    echo "项目目录: $PROJECT_DIR"
    echo "服务名称: $SERVICE_NAME"
    echo "域名: $DOMAIN"
    echo "API地址: http://$DOMAIN"
    echo
    echo "=== 管理命令 ==="
    echo "查看服务状态: systemctl status $SERVICE_NAME"
    echo "启动服务: systemctl start $SERVICE_NAME"
    echo "停止服务: systemctl stop $SERVICE_NAME"
    echo "重启服务: systemctl restart $SERVICE_NAME"
    echo "查看日志: journalctl -u $SERVICE_NAME -f"
    echo
    echo "=== 配置信息 ==="
    echo "✓ 数据库密码已预设为: lby-2002"
    echo "✓ API密钥环境变量已配置"
    echo "⚠ 请确保MySQL和Redis服务正常运行"
    echo "⚠ 建议运行SSL配置脚本以支持HTTPS"
}

# 主函数
main() {
    log_info "开始部署AI健康后端服务..."
    
    check_root
    check_go_environment
    check_dependencies
    create_project_dirs
    backup_existing
    deploy_code
    create_env_config
    build_application
    create_systemd_service
    configure_nginx
    configure_firewall
    start_services
    health_check
    show_deployment_info
    
    log_success "部署完成！"
}

# 执行主函数
main "$@" 