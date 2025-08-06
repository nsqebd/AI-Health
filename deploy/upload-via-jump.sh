#!/bin/bash

# 通过跳板机上传部署包脚本

set -e

# 配置信息
JUMP_HOST="jp.wepie.com"
JUMP_USER="libiyi"
JUMP_PORT="2222"
JUMP_KEY="~/Downloads/libiyi-jumpserver-2.pem"
TARGET_HOST="120.26.3.68"
TARGET_USER="root"
PACKAGE_PATH="/tmp/ai-health-deploy-*.tar.gz"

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

# 检查部署包
check_package() {
    log_info "检查部署包..."
    
    if ls ${PACKAGE_PATH} 1> /dev/null 2>&1; then
        PACKAGE_FILE=$(ls ${PACKAGE_PATH} | head -1)
        log_success "找到部署包: ${PACKAGE_FILE}"
        echo "📦 包大小: $(du -h ${PACKAGE_FILE} | cut -f1)"
    else
        log_error "未找到部署包: ${PACKAGE_PATH}"
        exit 1
    fi
}

# 方法1: 使用scp通过跳板机
upload_via_scp() {
    log_info "尝试通过SCP上传..."
    
    # 使用ProxyCommand通过跳板机
    scp -i ${JUMP_KEY} \
        -P ${JUMP_PORT} \
        -o ProxyCommand="ssh -i ${JUMP_KEY} -p ${JUMP_PORT} ${JUMP_USER}@${JUMP_HOST} -W %h:%p" \
        ${PACKAGE_FILE} \
        ${TARGET_USER}@${TARGET_HOST}:/tmp/
    
    if [ $? -eq 0 ]; then
        log_success "通过SCP上传成功"
        return 0
    else
        log_warning "SCP上传失败，尝试其他方法"
        return 1
    fi
}

# 方法2: 使用rsync通过跳板机
upload_via_rsync() {
    log_info "尝试通过rsync上传..."
    
    rsync -avz -e "ssh -i ${JUMP_KEY} -p ${JUMP_PORT} -o ProxyCommand='ssh -i ${JUMP_KEY} -p ${JUMP_PORT} ${JUMP_USER}@${JUMP_HOST} -W %h:%p'" \
        ${PACKAGE_FILE} \
        ${TARGET_USER}@${TARGET_HOST}:/tmp/
    
    if [ $? -eq 0 ]; then
        log_success "通过rsync上传成功"
        return 0
    else
        log_warning "rsync上传失败"
        return 1
    fi
}

# 方法3: 分步上传
upload_step_by_step() {
    log_info "尝试分步上传..."
    
    # 先上传到跳板机临时目录
    log_info "步骤1: 上传到跳板机..."
    ssh -i ${JUMP_KEY} -p ${JUMP_PORT} ${JUMP_USER}@${JUMP_HOST} "mkdir -p /tmp/ai-health-upload"
    
    scp -i ${JUMP_KEY} -P ${JUMP_PORT} ${PACKAGE_FILE} ${JUMP_USER}@${JUMP_HOST}:/tmp/ai-health-upload/
    
    if [ $? -ne 0 ]; then
        log_error "上传到跳板机失败"
        return 1
    fi
    
    # 从跳板机上传到目标服务器
    log_info "步骤2: 从跳板机上传到目标服务器..."
    ssh -i ${JUMP_KEY} -p ${JUMP_PORT} ${JUMP_USER}@${JUMP_HOST} "
        scp /tmp/ai-health-upload/${PACKAGE_FILE} ${TARGET_USER}@${TARGET_HOST}:/tmp/
        rm -rf /tmp/ai-health-upload
    "
    
    if [ $? -eq 0 ]; then
        log_success "分步上传成功"
        return 0
    else
        log_error "分步上传失败"
        return 1
    fi
}

# 验证上传
verify_upload() {
    log_info "验证上传结果..."
    
    ssh -i ${JUMP_KEY} -p ${JUMP_PORT} ${JUMP_USER}@${JUMP_HOST} "
        ssh ${TARGET_USER}@${TARGET_HOST} 'ls -la /tmp/ai-health-deploy-*.tar.gz 2>/dev/null || echo \"文件未找到\"'
    "
    
    if [ $? -eq 0 ]; then
        log_success "文件上传验证成功"
    else
        log_warning "文件上传验证失败"
    fi
}

# 显示手动上传说明
show_manual_upload() {
    log_warning "自动上传失败，请手动上传"
    echo ""
    echo "📋 手动上传步骤:"
    echo "1. 登录跳板机:"
    echo "   ssh -i ${JUMP_KEY} -p ${JUMP_PORT} ${JUMP_USER}@${JUMP_HOST}"
    echo ""
    echo "2. 在跳板机上上传到目标服务器:"
    echo "   scp ${PACKAGE_FILE} ${TARGET_USER}@${TARGET_HOST}:/tmp/"
    echo ""
    echo "3. 或者使用以下命令直接从本地通过跳板机上传:"
    echo "   scp -i ${JUMP_KEY} -P ${JUMP_PORT} -o ProxyCommand=\"ssh -i ${JUMP_KEY} -p ${JUMP_PORT} ${JUMP_USER}@${JUMP_HOST} -W %h:%p\" ${PACKAGE_FILE} ${TARGET_USER}@${TARGET_HOST}:/tmp/"
    echo ""
    echo "📦 部署包信息:"
    echo "   文件: ${PACKAGE_FILE}"
    echo "   大小: $(du -h ${PACKAGE_FILE} | cut -f1)"
}

# 主函数
main() {
    log_info "开始通过跳板机上传部署包..."
    
    check_package
    
    # 尝试不同的上传方法
    if upload_via_scp; then
        verify_upload
        log_success "上传完成！"
        return 0
    fi
    
    if upload_via_rsync; then
        verify_upload
        log_success "上传完成！"
        return 0
    fi
    
    if upload_step_by_step; then
        verify_upload
        log_success "上传完成！"
        return 0
    fi
    
    show_manual_upload
    return 1
}

# 运行主函数
main "$@" 