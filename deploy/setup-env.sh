#!/bin/bash

# AI健康管理系统 - 环境变量设置脚本
# 用途: 设置部署所需的环境变量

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

# 获取本机IP地址
get_local_ip() {
    # 尝试多种方法获取本机IP
    local ip=""
    
    # 方法1: 通过路由表获取
    ip=$(route get default 2>/dev/null | grep interface | awk '{print $2}' | head -1)
    if [ -n "$ip" ]; then
        ip=$(ifconfig "$ip" 2>/dev/null | grep "inet " | grep -v 127.0.0.1 | awk '{print $2}' | head -1)
    fi
    
    # 方法2: 通过网络接口获取
    if [ -z "$ip" ]; then
        ip=$(ifconfig 2>/dev/null | grep "inet " | grep -v 127.0.0.1 | awk '{print $2}' | head -1)
    fi
    
    # 方法3: 通过外部服务获取
    if [ -z "$ip" ]; then
        ip=$(curl -s ifconfig.me 2>/dev/null || curl -s ipinfo.io/ip 2>/dev/null)
    fi
    
    echo "$ip"
}

# 检测数据库连接
check_database() {
    log_info "检测数据库连接..."
    
    local host="${DB_HOST:-localhost}"
    local port="${DB_PORT:-3306}"
    local user="${DB_USER:-root}"
    
    if command -v mysql &> /dev/null; then
        if mysql -h "$host" -P "$port" -u "$user" -p"$DB_PASSWORD" -e "SELECT 1;" &>/dev/null; then
            log_success "数据库连接正常"
            return 0
        else
            log_error "数据库连接失败"
            return 1
        fi
    else
        log_warning "未找到mysql客户端，跳过数据库连接测试"
        return 0
    fi
}

# 检测Redis连接
check_redis() {
    log_info "检测Redis连接..."
    
    local host="${REDIS_HOST:-localhost}"
    local port="${REDIS_PORT:-6379}"
    
    if command -v redis-cli &> /dev/null; then
        if [ -n "$REDIS_PASSWORD" ]; then
            if redis-cli -h "$host" -p "$port" -a "$REDIS_PASSWORD" ping &>/dev/null; then
                log_success "Redis连接正常"
                return 0
            fi
        else
            if redis-cli -h "$host" -p "$port" ping &>/dev/null; then
                log_success "Redis连接正常"
                return 0
            fi
        fi
        log_error "Redis连接失败"
        return 1
    else
        log_warning "未找到redis-cli客户端，跳过Redis连接测试"
        return 0
    fi
}

# 设置环境变量
setup_environment() {
    log_info "设置部署环境变量..."
    
    # 获取本机IP
    local local_ip=$(get_local_ip)
    log_info "检测到本机IP: $local_ip"
    
    # 设置数据库配置
    if [ -z "$DB_HOST" ]; then
        export DB_HOST="$local_ip"
        log_info "设置 DB_HOST=$DB_HOST"
    fi
    
    if [ -z "$DB_PORT" ]; then
        export DB_PORT="3306"
        log_info "设置 DB_PORT=$DB_PORT"
    fi
    
    if [ -z "$DB_USER" ]; then
        export DB_USER="root"
        log_info "设置 DB_USER=$DB_USER"
    fi
    
    if [ -z "$DB_NAME" ]; then
        export DB_NAME="myai_db"
        log_info "设置 DB_NAME=$DB_NAME"
    fi
    
    # 获取数据库密码
    if [ -z "$DB_PASSWORD" ]; then
        log_warning "请输入数据库密码:"
        read -s DB_PASSWORD
        export DB_PASSWORD
        echo  # 换行
    fi
    
    # 设置Redis配置
    if [ -z "$REDIS_HOST" ]; then
        export REDIS_HOST="$local_ip"
        log_info "设置 REDIS_HOST=$REDIS_HOST"
    fi
    
    if [ -z "$REDIS_PORT" ]; then
        export REDIS_PORT="6379"
        log_info "设置 REDIS_PORT=$REDIS_PORT"
    fi
    
    if [ -z "$REDIS_DB" ]; then
        export REDIS_DB="0"
        log_info "设置 REDIS_DB=$REDIS_DB"
    fi
    
    # Redis密码（可选）
    if [ -z "$REDIS_PASSWORD" ]; then
        log_info "Redis密码（可选，直接回车跳过）:"
        read -s REDIS_PASSWORD
        export REDIS_PASSWORD
        echo  # 换行
    fi
    
    # 检查API密钥
    if [ -z "$DASHSCOPE_API_KEY" ]; then
        log_error "环境变量 DASHSCOPE_API_KEY 未设置"
        log_info "请在您的 shell 配置文件中设置此变量，例如:"
        log_info "echo 'export DASHSCOPE_API_KEY=your_api_key' >> ~/.zshrc"
        log_info "source ~/.zshrc"
        exit 1
    else
        log_success "DASHSCOPE_API_KEY 已设置"
    fi
    
    # 验证连接
    check_database
    check_redis
    
    log_success "环境变量设置完成"
}

# 保存环境变量到文件
save_env_file() {
    local env_file="$1"
    if [ -z "$env_file" ]; then
        env_file=".env.deploy"
    fi
    
    log_info "保存环境变量到 $env_file"
    
    cat > "$env_file" << EOF
# 部署环境变量配置
# 生成时间: $(date)

# 数据库配置
DB_HOST=$DB_HOST
DB_PORT=$DB_PORT
DB_USER=$DB_USER
DB_PASSWORD=$DB_PASSWORD
DB_NAME=$DB_NAME
DB_CHARSET=utf8mb4

# Redis配置
REDIS_HOST=$REDIS_HOST
REDIS_PORT=$REDIS_PORT
REDIS_PASSWORD=$REDIS_PASSWORD
REDIS_DB=$REDIS_DB

# AI服务配置
DASHSCOPE_API_KEY=$DASHSCOPE_API_KEY

# 服务器配置
PORT=8080
GIN_MODE=release
EOF
    
    log_success "环境变量已保存到 $env_file"
}

# 显示配置信息
show_config() {
    log_info "当前配置信息:"
    echo "
数据库配置:
  主机: $DB_HOST
  端口: $DB_PORT
  用户: $DB_USER
  数据库: $DB_NAME

Redis配置:
  主机: $REDIS_HOST
  端口: $REDIS_PORT
  数据库: $REDIS_DB

API配置:
  DASHSCOPE_API_KEY: ${DASHSCOPE_API_KEY:0:20}...
"
}

# 主函数
main() {
    log_info "开始设置环境变量..."
    
    setup_environment
    show_config
    
    # 询问是否保存到文件
    log_info "是否保存环境变量到文件? (y/n)"
    read -r save_to_file
    if [[ "$save_to_file" =~ ^[Yy]$ ]]; then
        save_env_file
    fi
    
    log_success "环境变量设置完成!"
}

# 如果直接运行此脚本
if [[ "${BASH_SOURCE[0]}" == "${0}" ]]; then
    main "$@"
fi 