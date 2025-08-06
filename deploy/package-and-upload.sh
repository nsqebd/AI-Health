#!/bin/bash

# 本地打包和上传脚本
# 服务器IP: 120.26.3.68

set -e

# 配置信息
SERVER_IP="120.26.3.68"
SERVER_USER="root"
REMOTE_DIR="/opt/ai-health"
PACKAGE_NAME="ai-health-deploy-$(date +%Y%m%d_%H%M%S).tar.gz"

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

# 检查依赖
check_dependencies() {
    log_info "检查本地依赖..."
    
    if ! command -v go &> /dev/null; then
        log_error "Go未安装，请先安装Go"
        exit 1
    fi
    
    if ! command -v tar &> /dev/null; then
        log_error "tar未安装"
        exit 1
    fi
    
    log_success "本地依赖检查通过"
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
    go build -o ai-health-backend-linux ./cmd/server
    
    if [ -f "ai-health-backend-linux" ]; then
        log_success "应用编译成功"
    else
        log_error "应用编译失败"
        exit 1
    fi
    
    cd ..
}

# 创建部署包
create_package() {
    log_info "创建部署包..."
    
    # 创建临时目录
    TEMP_DIR="/tmp/ai-health-deploy"
    rm -rf ${TEMP_DIR}
    mkdir -p ${TEMP_DIR}
    
    # 复制必要文件
    log_info "复制文件到临时目录..."
    
    # 后端文件
    cp backend/ai-health-backend-linux ${TEMP_DIR}/
    cp backend/env.example ${TEMP_DIR}/.env
    cp backend/scripts/init_db.sql ${TEMP_DIR}/
    
    # 部署脚本
    mkdir -p ${TEMP_DIR}/deploy
    cp deploy/deploy-debian-server.sh ${TEMP_DIR}/deploy/
    cp deploy/manage.sh ${TEMP_DIR}/deploy/
    cp deploy/check-versions.sh ${TEMP_DIR}/deploy/
    
    # 创建安装脚本
    cat > ${TEMP_DIR}/install.sh << 'EOF'
#!/bin/bash

# 自动安装脚本
set -e

echo "🚀 开始安装AI健康应用..."

# 创建应用目录
APP_DIR="/opt/ai-health"
mkdir -p ${APP_DIR}

# 复制文件
cp ai-health-backend-linux ${APP_DIR}/
cp .env ${APP_DIR}/
cp init_db.sql ${APP_DIR}/
cp -r deploy ${APP_DIR}/

# 设置权限
chmod +x ${APP_DIR}/ai-health-backend-linux
chmod +x ${APP_DIR}/deploy/*.sh

echo "✅ 文件安装完成"
echo "📁 应用目录: ${APP_DIR}"
echo ""
echo "🔧 下一步操作:"
echo "1. 运行部署脚本: cd ${APP_DIR} && ./deploy/deploy-debian-server.sh"
echo "2. 或运行管理脚本: cd ${APP_DIR} && ./deploy/manage.sh"
EOF

    chmod +x ${TEMP_DIR}/install.sh
    
    # 创建README
    cat > ${TEMP_DIR}/README.md << 'EOF'
# AI健康应用部署包

## 📦 包含内容
- ai-health-backend-linux: 编译好的Go应用
- .env: 环境配置文件
- init_db.sql: 数据库初始化脚本
- deploy/: 部署和管理脚本
- install.sh: 自动安装脚本

## 🚀 快速开始
1. 运行安装脚本: `./install.sh`
2. 进入应用目录: `cd /opt/ai-health`
3. 运行部署脚本: `./deploy/deploy-debian-server.sh`

## 📋 部署脚本说明
- deploy-debian-server.sh: 完整部署脚本（推荐）
- manage.sh: 服务管理脚本
- check-versions.sh: 版本检查脚本

## 🔧 环境要求
- Debian/Ubuntu系统
- 至少2GB内存
- 至少10GB磁盘空间
- 开放端口: 8080, 3306, 6379

## 📞 支持
如有问题，请查看日志文件或联系开发团队。
EOF

    # 打包
    cd /tmp
    tar -czf ${PACKAGE_NAME} ai-health-deploy/
    
    if [ -f "${PACKAGE_NAME}" ]; then
        log_success "部署包创建成功: ${PACKAGE_NAME}"
        echo "📦 包大小: $(du -h ${PACKAGE_NAME} | cut -f1)"
    else
        log_error "部署包创建失败"
        exit 1
    fi
    
    cd -
}

# 上传到服务器
upload_package() {
    log_info "上传部署包到服务器..."
    
    # 创建远程目录
    ssh ${SERVER_USER}@${SERVER_IP} "mkdir -p /tmp"
    
    # 上传包
    scp /tmp/${PACKAGE_NAME} ${SERVER_USER}@${SERVER_IP}:/tmp/
    
    if [ $? -eq 0 ]; then
        log_success "部署包上传成功"
    else
        log_error "部署包上传失败"
        exit 1
    fi
}

# 在服务器上解压和安装
install_on_server() {
    log_info "在服务器上安装应用..."
    
    ssh ${SERVER_USER}@${SERVER_IP} "
        cd /tmp
        
        # 解压部署包
        tar -xzf ${PACKAGE_NAME}
        
        # 运行安装脚本
        cd ai-health-deploy
        ./install.sh
        
        # 清理临时文件
        rm -rf /tmp/ai-health-deploy
        rm -f /tmp/${PACKAGE_NAME}
        
        echo '✅ 应用安装完成！'
    "
    
    log_success "服务器安装完成"
}

# 显示后续步骤
show_next_steps() {
    log_success "部署包创建和上传完成！"
    echo ""
    echo "📋 后续步骤:"
    echo "1. 登录服务器: ssh ${SERVER_USER}@${SERVER_IP}"
    echo "2. 进入应用目录: cd /opt/ai-health"
    echo "3. 运行部署脚本: ./deploy/deploy-debian-server.sh"
    echo ""
    echo "🔧 或者直接运行:"
    echo "ssh ${SERVER_USER}@${SERVER_IP} 'cd /opt/ai-health && ./deploy/deploy-debian-server.sh'"
    echo ""
    echo "📦 部署包信息:"
    echo "   文件名: ${PACKAGE_NAME}"
    echo "   大小: $(du -h /tmp/${PACKAGE_NAME} | cut -f1)"
    echo "   位置: /tmp/${PACKAGE_NAME}"
}

# 主函数
main() {
    log_info "开始创建和上传部署包..."
    
    check_dependencies
    build_application
    create_package
    upload_package
    
    read -p "是否在服务器上自动安装？(y/N): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        install_on_server
    fi
    
    show_next_steps
}

# 运行主函数
main "$@" 