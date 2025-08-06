#!/bin/bash

# AI健康管理系统 - 服务管理脚本
# 用途: 管理远程服务器上的应用服务

# 配置变量
SERVER_IP="121.40.185.65"
SERVER_USER="root"
REMOTE_APP_DIR="/opt/ai-health"
SERVICE_NAME="ai-health-backend"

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

# 启动服务
start_service() {
    log_info "启动服务..."
    ssh ${SERVER_USER}@${SERVER_IP} "systemctl start ${SERVICE_NAME}"
    sleep 2
    check_status
}

# 停止服务
stop_service() {
    log_info "停止服务..."
    ssh ${SERVER_USER}@${SERVER_IP} "systemctl stop ${SERVICE_NAME}"
    log_success "服务已停止"
}

# 重启服务
restart_service() {
    log_info "重启服务..."
    ssh ${SERVER_USER}@${SERVER_IP} "systemctl restart ${SERVICE_NAME}"
    sleep 3
    check_status
}

# 检查服务状态
check_status() {
    log_info "检查服务状态..."
    
    if ssh ${SERVER_USER}@${SERVER_IP} "systemctl is-active --quiet ${SERVICE_NAME}"; then
        log_success "服务正在运行"
        
        # 测试API
        if ssh ${SERVER_USER}@${SERVER_IP} "curl -s http://localhost:8080/ | grep -q 'MyAI Backend API'"; then
            log_success "API响应正常"
        else
            log_warning "API响应异常"
        fi
    else
        log_error "服务未运行"
    fi
    
    # 显示详细状态
    ssh ${SERVER_USER}@${SERVER_IP} "systemctl status ${SERVICE_NAME} --no-pager -l"
}

# 查看日志
view_logs() {
    local lines="${1:-50}"
    log_info "查看最近 $lines 行日志..."
    
    echo "=== 系统日志 ==="
    ssh ${SERVER_USER}@${SERVER_IP} "journalctl -u ${SERVICE_NAME} --no-pager -l -n $lines"
    
    echo ""
    echo "=== 应用日志 ==="
    ssh ${SERVER_USER}@${SERVER_IP} "tail -n $lines ${REMOTE_APP_DIR}/logs/app.log 2>/dev/null || echo '应用日志文件不存在'"
    
    echo ""
    echo "=== 错误日志 ==="
    ssh ${SERVER_USER}@${SERVER_IP} "tail -n $lines ${REMOTE_APP_DIR}/logs/error.log 2>/dev/null || echo '错误日志文件不存在'"
}

# 实时查看日志
follow_logs() {
    log_info "实时查看日志 (Ctrl+C 停止)..."
    ssh ${SERVER_USER}@${SERVER_IP} "journalctl -u ${SERVICE_NAME} -f"
}

# 查看系统资源使用情况
check_resources() {
    log_info "检查系统资源使用情况..."
    
    ssh ${SERVER_USER}@${SERVER_IP} "echo '=== CPU和内存使用 ==='
top -bn1 | head -n 20

echo ''
echo '=== 磁盘使用 ==='
df -h

echo ''
echo '=== 服务进程 ==='
ps aux | grep ${SERVICE_NAME} | grep -v grep || echo '服务进程未找到'

echo ''
echo '=== 网络连接 ==='
netstat -tlnp | grep :8080 || echo '端口8080未监听'"
}

# 清理日志
clean_logs() {
    log_info "清理日志文件..."
    
    ssh ${SERVER_USER}@${SERVER_IP} "
    # 清理应用日志
    if [ -f ${REMOTE_APP_DIR}/logs/app.log ]; then
        > ${REMOTE_APP_DIR}/logs/app.log
        echo '应用日志已清理'
    fi
    
    if [ -f ${REMOTE_APP_DIR}/logs/error.log ]; then
        > ${REMOTE_APP_DIR}/logs/error.log
        echo '错误日志已清理'
    fi
    
    # 清理系统日志（保留最近100条）
    journalctl --vacuum-files=1 --vacuum-time=1d
    "
    
    log_success "日志清理完成"
}

# 备份应用
backup_app() {
    local backup_name="ai-health-backup-$(date +%Y%m%d-%H%M%S)"
    log_info "备份应用到 $backup_name..."
    
    ssh ${SERVER_USER}@${SERVER_IP} "
    mkdir -p /opt/backups
    tar -czf /opt/backups/${backup_name}.tar.gz -C ${REMOTE_APP_DIR} .
    echo '备份完成: /opt/backups/${backup_name}.tar.gz'
    
    # 保留最近5个备份
    cd /opt/backups
    ls -t ai-health-backup-*.tar.gz | tail -n +6 | xargs rm -f 2>/dev/null || true
    echo '备份文件列表:'
    ls -la ai-health-backup-*.tar.gz 2>/dev/null || echo '无备份文件'
    "
}

# 更新环境变量
update_env() {
    log_info "更新环境变量..."
    
    # 上传新的环境变量文件
    if [ -f ".env.deploy" ]; then
        scp .env.deploy ${SERVER_USER}@${SERVER_IP}:${REMOTE_APP_DIR}/.env
        log_success "环境变量文件已更新"
        
        # 重启服务以应用新配置
        restart_service
    else
        log_error "本地环境变量文件 .env.deploy 不存在"
        log_info "请先运行 ./setup-env.sh 生成环境变量文件"
    fi
}

# 显示帮助信息
show_help() {
    echo "AI健康管理系统 - 服务管理脚本"
    echo ""
    echo "用法: $0 [command]"
    echo ""
    echo "可用命令:"
    echo "  start          启动服务"
    echo "  stop           停止服务"
    echo "  restart        重启服务"
    echo "  status         检查服务状态"
    echo "  logs [lines]   查看日志（默认50行）"
    echo "  follow         实时查看日志"
    echo "  resources      检查系统资源"
    echo "  clean          清理日志文件"
    echo "  backup         备份应用"
    echo "  update-env     更新环境变量"
    echo "  help           显示此帮助信息"
    echo ""
    echo "示例:"
    echo "  $0 status      # 检查服务状态"
    echo "  $0 logs 100    # 查看最近100行日志"
    echo "  $0 restart     # 重启服务"
}

# 主函数
main() {
    case "${1:-status}" in
        "start")
            start_service
            ;;
        "stop")
            stop_service
            ;;
        "restart")
            restart_service
            ;;
        "status")
            check_status
            ;;
        "logs")
            view_logs "${2:-50}"
            ;;
        "follow")
            follow_logs
            ;;
        "resources")
            check_resources
            ;;
        "clean")
            clean_logs
            ;;
        "backup")
            backup_app
            ;;
        "update-env")
            update_env
            ;;
        "help"|"-h"|"--help")
            show_help
            ;;
        *)
            log_error "未知命令: $1"
            show_help
            exit 1
            ;;
    esac
}

# 如果直接运行此脚本
if [[ "${BASH_SOURCE[0]}" == "${0}" ]]; then
    main "$@"
fi 