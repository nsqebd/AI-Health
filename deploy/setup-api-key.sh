#!/bin/bash

# API密钥设置脚本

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

# 从本机获取API密钥
get_api_key_from_local() {
    log_info "从本机环境变量获取API密钥..."
    
    # 检查本机环境变量
    if [[ -n "$DASHSCOPE_API_KEY" ]]; then
        log_success "找到本机API密钥"
        echo "API密钥: ${DASHSCOPE_API_KEY:0:10}..."
        return 0
    else
        log_warning "本机环境变量中未找到DASHSCOPE_API_KEY"
        return 1
    fi
}

# 手动输入API密钥
input_api_key_manually() {
    log_info "请手动输入API密钥..."
    
    read -p "请输入DASHSCOPE_API_KEY: " api_key
    
    if [[ -n "$api_key" ]]; then
        DASHSCOPE_API_KEY="$api_key"
        log_success "API密钥已输入"
        return 0
    else
        log_error "API密钥不能为空"
        return 1
    fi
}

# 设置API密钥到系统环境
set_api_key_to_system() {
    log_info "设置API密钥到系统环境..."
    
    # 添加到系统环境变量
    if ! grep -q "DASHSCOPE_API_KEY" /etc/environment; then
        echo "DASHSCOPE_API_KEY=$DASHSCOPE_API_KEY" >> /etc/environment
        log_success "API密钥已添加到系统环境变量"
    else
        # 更新现有的API密钥
        sed -i "s/DASHSCOPE_API_KEY=.*/DASHSCOPE_API_KEY=$DASHSCOPE_API_KEY/" /etc/environment
        log_success "API密钥已更新"
    fi
    
    # 导出到当前会话
    export DASHSCOPE_API_KEY="$DASHSCOPE_API_KEY"
}

# 更新systemd服务配置
update_systemd_service() {
    log_info "更新systemd服务配置..."
    
    # 检查服务是否存在
    if [[ ! -f "/etc/systemd/system/$SERVICE_NAME.service" ]]; then
        log_error "服务 $SERVICE_NAME 不存在，请先运行部署脚本"
        return 1
    fi
    
    # 更新服务配置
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
Environment=DASHSCOPE_API_KEY=$DASHSCOPE_API_KEY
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
    
    log_success "systemd服务配置已更新"
}

# 重启服务
restart_service() {
    log_info "重启服务以应用新的API密钥..."
    
    if systemctl is-active --quiet $SERVICE_NAME; then
        systemctl restart $SERVICE_NAME
        sleep 3
        
        if systemctl is-active --quiet $SERVICE_NAME; then
            log_success "服务重启成功"
        else
            log_error "服务重启失败"
            return 1
        fi
    else
        log_warning "服务未运行，尝试启动..."
        systemctl start $SERVICE_NAME
    fi
}

# 验证API密钥
verify_api_key() {
    log_info "验证API密钥配置..."
    
    # 检查环境变量
    if [[ -n "$DASHSCOPE_API_KEY" ]]; then
        log_success "✓ 环境变量设置正确"
    else
        log_error "✗ 环境变量设置失败"
        return 1
    fi
    
    # 检查服务环境变量
    local service_env=$(systemctl show $SERVICE_NAME --property=Environment | grep DASHSCOPE_API_KEY)
    if [[ -n "$service_env" ]]; then
        log_success "✓ 服务环境变量配置正确"
    else
        log_error "✗ 服务环境变量配置失败"
        return 1
    fi
    
    # 测试API调用（可选）
    log_info "测试API密钥是否有效..."
    if curl -f -s http://localhost:8080/ > /dev/null; then
        log_success "✓ API服务响应正常"
    else
        log_warning "⚠ API服务无响应，请检查服务状态"
    fi
}

# 显示配置信息
show_config_info() {
    echo
    echo "=== API密钥配置信息 ==="
    echo "API密钥: ${DASHSCOPE_API_KEY:0:10}..."
    echo "服务名称: $SERVICE_NAME"
    echo "项目目录: $PROJECT_DIR"
    echo "配置时间: $(date)"
    echo
    echo "=== 管理命令 ==="
    echo "查看服务状态: systemctl status $SERVICE_NAME"
    echo "查看日志: journalctl -u $SERVICE_NAME -f"
    echo "重启服务: systemctl restart $SERVICE_NAME"
    echo "查看环境变量: systemctl show $SERVICE_NAME --property=Environment"
    echo
}

# 主函数
main() {
    log_info "开始配置API密钥..."
    
    check_root
    
    # 获取API密钥
    if ! get_api_key_from_local; then
        if ! input_api_key_manually; then
            log_error "无法获取API密钥，配置失败"
            exit 1
        fi
    fi
    
    # 设置API密钥
    set_api_key_to_system
    update_systemd_service
    restart_service
    verify_api_key
    show_config_info
    
    log_success "API密钥配置完成！"
}

# 执行主函数
main "$@" 