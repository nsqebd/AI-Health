#!/bin/bash

# AI健康后端更新脚本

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

# 检查服务是否存在
check_service_exists() {
    if ! systemctl list-unit-files | grep -q "$SERVICE_NAME.service"; then
        log_error "服务 $SERVICE_NAME 不存在，请先运行 deploy.sh 进行部署"
        exit 1
    fi
}

# 备份当前版本
backup_current_version() {
    log_info "备份当前版本..."
    
    local backup_name="update_backup_$(date +%Y%m%d_%H%M%S)"
    mkdir -p $PROJECT_DIR/backup
    
    if [[ -f "$PROJECT_DIR/$SERVICE_NAME" ]]; then
        cp $PROJECT_DIR/$SERVICE_NAME $PROJECT_DIR/backup/$backup_name
        log_success "当前版本已备份: $backup_name"
    fi
}

# 停止服务
stop_service() {
    log_info "停止服务..."
    
    if systemctl is-active --quiet $SERVICE_NAME; then
        systemctl stop $SERVICE_NAME
        log_success "服务已停止"
    else
        log_warning "服务未运行"
    fi
}

# 更新代码
update_code() {
    log_info "更新后端代码..."
    
    # 备份现有代码
    if [[ -d "$BACKEND_DIR" ]]; then
        local code_backup="code_backup_$(date +%Y%m%d_%H%M%S)"
        cp -r $BACKEND_DIR $PROJECT_DIR/backup/$code_backup
        log_success "代码已备份: $code_backup"
    fi
    
    # 复制新代码
    cp -r ../backend $PROJECT_DIR/
    
    # 设置权限
    chown -R root:root $PROJECT_DIR
    chmod -R 755 $PROJECT_DIR
    
    log_success "代码更新完成"
}

# 重新编译应用
rebuild_application() {
    log_info "重新编译应用..."
    
    cd $BACKEND_DIR
    
    # 设置Go环境变量
    export GOROOT=$GO_PATH
    export GOPATH=$HOME/go
    export PATH=$GOROOT/bin:$GOPATH/bin:$PATH
    
    # 下载依赖
    go mod download
    
    # 编译应用
    go build -o $PROJECT_DIR/$SERVICE_NAME ./cmd/server/
    
    log_success "应用重新编译完成"
}

# 启动服务
start_service() {
    log_info "启动服务..."
    
    systemctl start $SERVICE_NAME
    
    # 检查服务状态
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

# 回滚功能
rollback() {
    log_warning "检测到更新失败，开始回滚..."
    
    # 停止服务
    if systemctl is-active --quiet $SERVICE_NAME; then
        systemctl stop $SERVICE_NAME
    fi
    
    # 查找最新的备份
    local latest_backup=$(ls -t $PROJECT_DIR/backup/update_backup_* 2>/dev/null | head -1)
    
    if [[ -n "$latest_backup" ]]; then
        cp $latest_backup $PROJECT_DIR/$SERVICE_NAME
        log_success "已回滚到上一个版本"
        
        # 启动服务
        systemctl start $SERVICE_NAME
        if systemctl is-active --quiet $SERVICE_NAME; then
            log_success "回滚后服务启动成功"
        else
            log_error "回滚后服务启动失败"
        fi
    else
        log_error "未找到可用的备份文件"
    fi
}

# 显示更新信息
show_update_info() {
    log_info "更新完成！"
    echo
    echo "=== 更新信息 ==="
    echo "项目名称: $PROJECT_NAME"
    echo "项目目录: $PROJECT_DIR"
    echo "服务名称: $SERVICE_NAME"
    echo "更新时间: $(date)"
    echo
    echo "=== 管理命令 ==="
    echo "查看服务状态: systemctl status $SERVICE_NAME"
    echo "查看日志: journalctl -u $SERVICE_NAME -f"
    echo "重启服务: systemctl restart $SERVICE_NAME"
}

# 主函数
main() {
    log_info "开始更新AI健康后端服务..."
    
    check_root
    check_service_exists
    backup_current_version
    stop_service
    update_code
    rebuild_application
    start_service
    
    # 健康检查，如果失败则回滚
    if ! health_check; then
        rollback
        exit 1
    fi
    
    show_update_info
    log_success "更新完成！"
}

# 执行主函数
main "$@" 