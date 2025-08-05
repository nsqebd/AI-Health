#!/bin/bash

# 自动部署设置脚本
# 一键配置webhook自动部署

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 配置变量
PROJECT_DIR="/opt/ai-health"
WEBHOOK_PORT="8088"
WEBHOOK_SECRET="ai-health-webhook-$(date +%s)"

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

# 获取服务器IP
get_server_ip() {
    log_info "获取服务器IP地址..."
    
    # 尝试多种方式获取IP
    SERVER_IP=$(curl -s ifconfig.me 2>/dev/null || curl -s ipinfo.io/ip 2>/dev/null || hostname -I | awk '{print $1}')
    
    if [[ -z "$SERVER_IP" ]]; then
        log_warning "无法自动获取服务器IP，请手动输入"
        read -p "请输入服务器IP地址: " SERVER_IP
    else
        log_success "服务器IP: $SERVER_IP"
    fi
}

# 安装Python依赖
install_python_deps() {
    log_info "检查Python环境..."
    
    if ! command -v python3 &> /dev/null; then
        log_info "安装Python3..."
        apt update
        apt install -y python3 python3-pip
    fi
    
    log_success "Python环境检查完成"
}

# 创建项目目录
create_project_dirs() {
    log_info "创建项目目录..."
    
    mkdir -p "$PROJECT_DIR"
    mkdir -p "$PROJECT_DIR/deploy"
    mkdir -p "$PROJECT_DIR/logs"
    
    log_success "项目目录创建完成"
}

# 复制部署文件
copy_deploy_files() {
    log_info "复制部署文件..."
    
    # 复制webhook部署脚本
    cp deploy/webhook-deploy.sh "$PROJECT_DIR/deploy/"
    chmod +x "$PROJECT_DIR/deploy/webhook-deploy.sh"
    
    # 复制webhook服务器
    cp deploy/webhook-server.py "$PROJECT_DIR/deploy/"
    chmod +x "$PROJECT_DIR/deploy/webhook-server.py"
    
    # 更新webhook服务器中的密钥
    sed -i "s/your-webhook-secret/$WEBHOOK_SECRET/" "$PROJECT_DIR/deploy/webhook-server.py"
    
    log_success "部署文件复制完成"
}

# 创建systemd服务
create_webhook_service() {
    log_info "创建webhook服务..."
    
    cat > /etc/systemd/system/webhook-server.service << EOF
[Unit]
Description=Webhook Server for Auto Deployment
After=network.target

[Service]
Type=simple
User=root
Group=root
WorkingDirectory=$PROJECT_DIR/deploy
ExecStart=/usr/bin/python3 $PROJECT_DIR/deploy/webhook-server.py
Restart=always
RestartSec=5
StandardOutput=journal
StandardError=journal
SyslogIdentifier=webhook-server

[Install]
WantedBy=multi-user.target
EOF

    systemctl daemon-reload
    systemctl enable webhook-server
    systemctl start webhook-server
    
    log_success "Webhook服务创建完成"
}

# 配置防火墙
configure_firewall() {
    log_info "配置防火墙..."
    
    if command -v ufw &> /dev/null; then
        ufw allow $WEBHOOK_PORT/tcp
        log_success "UFW防火墙已开放端口 $WEBHOOK_PORT"
    elif command -v firewall-cmd &> /dev/null; then
        firewall-cmd --permanent --add-port=$WEBHOOK_PORT/tcp
        firewall-cmd --reload
        log_success "firewalld防火墙已开放端口 $WEBHOOK_PORT"
    else
        log_warning "未检测到防火墙，请手动开放端口 $WEBHOOK_PORT"
    fi
}

# 测试webhook服务器
test_webhook_server() {
    log_info "测试webhook服务器..."
    
    sleep 3
    
    if curl -f -s "http://localhost:$WEBHOOK_PORT" > /dev/null; then
        log_success "Webhook服务器运行正常"
    else
        log_error "Webhook服务器测试失败"
        return 1
    fi
}

# 显示配置信息
show_config_info() {
    echo
    echo "=== 自动部署配置完成 ==="
    echo "Webhook URL: http://$SERVER_IP:$WEBHOOK_PORT"
    echo "Webhook Secret: $WEBHOOK_SECRET"
    echo "项目目录: $PROJECT_DIR"
    echo
    echo "=== GitLab Webhook配置 ==="
    echo "1. 进入您的GitLab项目"
    echo "2. 点击 Settings → Webhooks"
    echo "3. 添加新的webhook："
    echo "   - URL: http://$SERVER_IP:$WEBHOOK_PORT"
    echo "   - Secret Token: $WEBHOOK_SECRET"
    echo "   - Triggers: 选择 Push events"
    echo "4. 点击 Add webhook"
    echo
    echo "=== 管理命令 ==="
    echo "查看webhook服务状态: systemctl status webhook-server"
    echo "查看webhook日志: journalctl -u webhook-server -f"
    echo "重启webhook服务: systemctl restart webhook-server"
    echo "查看部署日志: tail -f /var/log/webhook-deploy.log"
    echo
    echo "=== 测试自动部署 ==="
    echo "推送代码到GitLab后，服务器会自动："
    echo "1. 拉取最新代码"
    echo "2. 重新编译应用"
    echo "3. 重启服务"
    echo
}

# 主函数
main() {
    log_info "开始设置自动部署..."
    
    check_root
    get_server_ip
    install_python_deps
    create_project_dirs
    copy_deploy_files
    create_webhook_service
    configure_firewall
    
    if test_webhook_server; then
        show_config_info
        log_success "自动部署设置完成！"
    else
        log_error "自动部署设置失败！"
        exit 1
    fi
}

# 执行主函数
main "$@" 