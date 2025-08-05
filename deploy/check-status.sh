#!/bin/bash

# 服务状态检查脚本

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 配置变量
SERVICE_NAME="ai-health-backend"
DOMAIN="libiyi-sc.wepie.com"
PROJECT_DIR="/opt/ai-health"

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

# 检查服务状态
check_service_status() {
    log_info "检查应用服务状态..."
    
    if systemctl is-active --quiet $SERVICE_NAME; then
        log_success "✓ 应用服务运行正常"
        
        # 显示服务详细信息
        echo "  服务名称: $SERVICE_NAME"
        echo "  运行时间: $(systemctl show $SERVICE_NAME --property=ActiveEnterTimestamp | cut -d= -f2)"
        echo "  进程ID: $(systemctl show $SERVICE_NAME --property=MainPID | cut -d= -f2)"
    else
        log_error "✗ 应用服务未运行"
        echo "  尝试启动服务..."
        systemctl start $SERVICE_NAME
        sleep 2
        
        if systemctl is-active --quiet $SERVICE_NAME; then
            log_success "✓ 服务启动成功"
        else
            log_error "✗ 服务启动失败"
        fi
    fi
}

# 检查端口监听
check_port_listening() {
    log_info "检查端口监听状态..."
    
    if netstat -tlnp | grep -q ":8080 "; then
        log_success "✓ 端口8080监听正常"
        echo "  监听地址: $(netstat -tlnp | grep :8080 | awk '{print $4}')"
        echo "  进程信息: $(netstat -tlnp | grep :8080 | awk '{print $7}')"
    else
        log_error "✗ 端口8080未监听"
    fi
}

# 检查Nginx状态
check_nginx_status() {
    log_info "检查Nginx状态..."
    
    if command -v nginx &> /dev/null; then
        if systemctl is-active --quiet nginx; then
            log_success "✓ Nginx服务运行正常"
            
            # 测试Nginx配置
            if nginx -t &> /dev/null; then
                log_success "✓ Nginx配置正确"
            else
                log_error "✗ Nginx配置有误"
            fi
        else
            log_error "✗ Nginx服务未运行"
        fi
    else
        log_warning "⚠ Nginx未安装"
    fi
}

# 检查API接口
check_api_endpoints() {
    log_info "检查API接口..."
    
    # 检查本地API
    if curl -f -s http://localhost:8080/ > /dev/null; then
        log_success "✓ 本地API接口响应正常"
    else
        log_error "✗ 本地API接口无响应"
    fi
    
    # 检查域名API
    if curl -f -s http://$DOMAIN/ > /dev/null; then
        log_success "✓ 域名API接口响应正常"
    else
        log_warning "⚠ 域名API接口无响应"
    fi
    
    # 检查HTTPS API（如果配置了SSL）
    if curl -f -s -k https://$DOMAIN/ > /dev/null; then
        log_success "✓ HTTPS API接口响应正常"
    else
        log_warning "⚠ HTTPS API接口无响应（可能未配置SSL）"
    fi
}

# 检查数据库连接
check_database_connection() {
    log_info "检查数据库连接..."
    
    if command -v mysql &> /dev/null; then
        # 尝试从配置文件读取数据库信息
        if [[ -f "$PROJECT_DIR/config/.env" ]]; then
            source $PROJECT_DIR/config/.env
            
            if mysql -h$DB_HOST -P$DB_PORT -u$DB_USER -p$DB_PASSWORD -e "SELECT 1;" &> /dev/null; then
                log_success "✓ MySQL数据库连接正常"
            else
                log_error "✗ MySQL数据库连接失败"
            fi
        else
            log_warning "⚠ 未找到数据库配置文件"
        fi
    else
        log_warning "⚠ MySQL客户端未安装"
    fi
}

# 检查Redis连接
check_redis_connection() {
    log_info "检查Redis连接..."
    
    if command -v redis-cli &> /dev/null; then
        # 尝试从配置文件读取Redis信息
        if [[ -f "$PROJECT_DIR/config/.env" ]]; then
            source $PROJECT_DIR/config/.env
            
            if redis-cli -h $REDIS_HOST -p $REDIS_PORT ping &> /dev/null; then
                log_success "✓ Redis连接正常"
            else
                log_error "✗ Redis连接失败"
            fi
        else
            log_warning "⚠ 未找到Redis配置文件"
        fi
    else
        log_warning "⚠ Redis客户端未安装"
    fi
}

# 检查系统资源
check_system_resources() {
    log_info "检查系统资源..."
    
    # 检查内存使用
    local mem_usage=$(free | grep Mem | awk '{printf "%.1f", $3/$2 * 100.0}')
    echo "  内存使用率: ${mem_usage}%"
    
    if (( $(echo "$mem_usage < 80" | bc -l) )); then
        log_success "✓ 内存使用正常"
    else
        log_warning "⚠ 内存使用率较高"
    fi
    
    # 检查磁盘使用
    local disk_usage=$(df / | tail -1 | awk '{print $5}' | sed 's/%//')
    echo "  磁盘使用率: ${disk_usage}%"
    
    if [[ $disk_usage -lt 80 ]]; then
        log_success "✓ 磁盘使用正常"
    else
        log_warning "⚠ 磁盘使用率较高"
    fi
    
    # 检查CPU负载
    local cpu_load=$(uptime | awk -F'load average:' '{print $2}' | awk '{print $1}' | sed 's/,//')
    echo "  CPU负载: $cpu_load"
    
    if (( $(echo "$cpu_load < 2.0" | bc -l) )); then
        log_success "✓ CPU负载正常"
    else
        log_warning "⚠ CPU负载较高"
    fi
}

# 检查日志文件
check_log_files() {
    log_info "检查日志文件..."
    
    # 检查应用日志
    if journalctl -u $SERVICE_NAME --no-pager -n 1 &> /dev/null; then
        log_success "✓ 应用日志正常"
        echo "  最新日志: $(journalctl -u $SERVICE_NAME --no-pager -n 1 --no-full | tail -1)"
    else
        log_warning "⚠ 应用日志异常"
    fi
    
    # 检查Nginx日志
    if [[ -f "/var/log/nginx/$DOMAIN.access.log" ]]; then
        log_success "✓ Nginx访问日志存在"
    else
        log_warning "⚠ Nginx访问日志不存在"
    fi
    
    if [[ -f "/var/log/nginx/$DOMAIN.error.log" ]]; then
        log_success "✓ Nginx错误日志存在"
    else
        log_warning "⚠ Nginx错误日志不存在"
    fi
}

# 检查SSL证书
check_ssl_certificate() {
    log_info "检查SSL证书..."
    
    if command -v certbot &> /dev/null; then
        local cert_info=$(certbot certificates 2>/dev/null | grep -A 5 "$DOMAIN")
        
        if [[ -n "$cert_info" ]]; then
            log_success "✓ SSL证书存在"
            
            # 检查证书过期时间
            local expiry_date=$(echo "$cert_info" | grep "VALID" | awk '{print $2}')
            if [[ -n "$expiry_date" ]]; then
                echo "  证书有效期: $expiry_date"
            fi
        else
            log_warning "⚠ 未找到SSL证书"
        fi
    else
        log_warning "⚠ Certbot未安装"
    fi
}

# 检查防火墙状态
check_firewall_status() {
    log_info "检查防火墙状态..."
    
    if command -v ufw &> /dev/null; then
        if ufw status | grep -q "Status: active"; then
            log_success "✓ UFW防火墙已启用"
            echo "  开放端口: $(ufw status | grep ALLOW | awk '{print $1}' | tr '\n' ' ')"
        else
            log_warning "⚠ UFW防火墙未启用"
        fi
    elif command -v firewall-cmd &> /dev/null; then
        if firewall-cmd --state &> /dev/null; then
            log_success "✓ firewalld防火墙已启用"
        else
            log_warning "⚠ firewalld防火墙未启用"
        fi
    else
        log_warning "⚠ 未检测到防火墙"
    fi
}

# 显示服务信息
show_service_info() {
    echo
    echo "=== 服务信息 ==="
    echo "服务名称: $SERVICE_NAME"
    echo "项目目录: $PROJECT_DIR"
    echo "域名: $DOMAIN"
    echo "检查时间: $(date)"
    echo
}

# 显示管理命令
show_management_commands() {
    echo "=== 管理命令 ==="
    echo "启动服务: systemctl start $SERVICE_NAME"
    echo "停止服务: systemctl stop $SERVICE_NAME"
    echo "重启服务: systemctl restart $SERVICE_NAME"
    echo "查看状态: systemctl status $SERVICE_NAME"
    echo "查看日志: journalctl -u $SERVICE_NAME -f"
    echo "测试配置: nginx -t"
    echo "重载Nginx: systemctl reload nginx"
    echo
}

# 主函数
main() {
    echo "AI健康后端服务状态检查"
    echo "========================"
    
    show_service_info
    
    check_service_status
    check_port_listening
    check_nginx_status
    check_api_endpoints
    check_database_connection
    check_redis_connection
    check_system_resources
    check_log_files
    check_ssl_certificate
    check_firewall_status
    
    show_management_commands
    
    log_info "状态检查完成！"
}

# 执行主函数
main "$@" 