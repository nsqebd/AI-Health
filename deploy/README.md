# AI健康后端部署指南

本文档详细说明了如何将AI健康后端服务部署到服务器上，支持外部网络访问。

## 系统要求

- **操作系统**: Ubuntu 18.04+ / CentOS 7+ / RHEL 7+
- **Go版本**: 1.24.5
- **内存**: 最少2GB，推荐4GB+
- **磁盘**: 最少10GB可用空间
- **网络**: 支持80和443端口访问
- **域名**: libiyi-sc.wepie.com（已配置DNS解析）

## 部署脚本说明

### 1. quick-deploy.sh（推荐）
一键部署脚本，自动完成所有步骤：
- 安装系统依赖
- 部署后端应用
- 自动配置SSL证书
- 执行健康检查

### 2. install-dependencies.sh
系统依赖安装脚本，自动安装：
- Go 1.24.5
- Nginx
- Git, Curl, Wget等基础工具
- 防火墙配置
- 系统用户创建

### 3. deploy.sh
主要部署脚本，包含：
- 环境检查
- 代码部署
- 应用编译
- systemd服务配置
- Nginx反向代理配置
- 防火墙配置
- 健康检查

### 4. setup-api-key.sh
API密钥配置脚本：
- 从本机环境变量自动获取API密钥
- 手动输入API密钥
- 更新systemd服务配置

### 5. update.sh
应用更新脚本，包含：
- 自动备份当前版本
- 代码更新
- 重新编译
- 健康检查和自动回滚

### 6. ssl-setup.sh
SSL证书配置脚本，支持：
- Let's Encrypt自动证书
- 手动SSL证书配置
- 证书自动续期

### 7. check-status.sh
服务状态检查脚本：
- 全面检查服务运行状态
- 系统资源监控
- 数据库和Redis连接检查

## 部署步骤

### 第一步：准备服务器环境

1. **登录服务器**
```bash
ssh root@your-server-ip
```

2. **上传项目代码**
```bash
# 将整个项目目录上传到服务器
scp -r /path/to/ai-health root@your-server-ip:/tmp/
```

3. **进入项目目录**
```bash
cd /tmp/ai-health
```

### 第二步：一键部署（推荐）

```bash
# 给脚本执行权限
chmod +x deploy/quick-deploy.sh

# 运行一键部署脚本
sudo ./deploy/quick-deploy.sh
```

**注意**：一键部署会自动完成所有步骤，包括：
- 安装系统依赖
- 部署应用
- 自动配置SSL证书
- 执行健康检查

### 第三步：配置API密钥

如果一键部署后需要配置API密钥：
```bash
# 从本机环境变量自动获取API密钥
sudo ./deploy/setup-api-key.sh
```

### 第三步：配置环境变量

1. **设置AI API密钥**
```bash
# 方法1：从本机环境变量自动获取（推荐）
sudo ./deploy/setup-api-key.sh

# 方法2：手动设置
export DASHSCOPE_API_KEY="your_api_key_here"
```

2. **编辑环境配置文件（可选）**
```bash
vim /opt/ai-health/config/.env
```

默认配置（已预设数据库密码）：
```env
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

# 服务器配置
PORT=8080
GIN_MODE=release
```

### 第四步：部署应用

```bash
# 给脚本执行权限
chmod +x deploy/deploy.sh

# 运行部署脚本
sudo ./deploy/deploy.sh
```

### 第五步：配置SSL证书（可选）

```bash
# 给脚本执行权限
chmod +x deploy/ssl-setup.sh

# 运行SSL配置脚本
sudo ./deploy/ssl-setup.sh
```

**注意**：一键部署脚本会自动配置Let's Encrypt SSL证书，无需手动操作。

## 服务管理

### 查看服务状态
```bash
systemctl status ai-health-backend
```

### 启动服务
```bash
systemctl start ai-health-backend
```

### 停止服务
```bash
systemctl stop ai-health-backend
```

### 重启服务
```bash
systemctl restart ai-health-backend
```

### 查看日志
```bash
# 查看实时日志
journalctl -u ai-health-backend -f

# 查看最近的日志
journalctl -u ai-health-backend -n 100
```

### 查看Nginx状态
```bash
systemctl status nginx
nginx -t  # 测试配置
```

## 应用更新

当需要更新应用时，使用更新脚本：

```bash
# 给脚本执行权限
chmod +x deploy/update.sh

# 运行更新脚本
sudo ./deploy/update.sh
```

更新脚本会自动：
1. 备份当前版本
2. 更新代码
3. 重新编译
4. 健康检查
5. 失败时自动回滚

## 监控和维护

### 健康检查
```bash
# 检查服务状态
curl -f http://localhost:8080/

# 检查端口监听
netstat -tlnp | grep :8080

# 检查Nginx状态
curl -f http://libiyi-sc.wepie.com/
```

### 日志监控
```bash
# 应用日志
tail -f /var/log/ai-health-backend.log

# Nginx访问日志
tail -f /var/log/nginx/libiyi-sc.wepie.com.access.log

# Nginx错误日志
tail -f /var/log/nginx/libiyi-sc.wepie.com.error.log
```

### 性能监控
```bash
# 查看系统资源使用
htop
df -h
free -h

# 查看网络连接
netstat -an | grep :8080
```

## 故障排除

### 常见问题

1. **服务启动失败**
   - 检查配置文件：`/opt/ai-health/config/.env`
   - 检查数据库连接
   - 查看日志：`journalctl -u ai-health-backend`

2. **Nginx配置错误**
   - 测试配置：`nginx -t`
   - 检查语法错误
   - 查看错误日志

3. **SSL证书问题**
   - 检查证书状态：`certbot certificates`
   - 手动续期：`certbot renew`
   - 查看续期日志：`tail -f /var/log/ssl-renew.log`

4. **端口被占用**
   - 检查端口占用：`netstat -tlnp | grep :8080`
   - 停止冲突服务
   - 修改配置文件中的端口

### 回滚操作

如果更新后出现问题，可以手动回滚：

```bash
# 停止服务
systemctl stop ai-health-backend

# 恢复备份
cp /opt/ai-health/backup/update_backup_YYYYMMDD_HHMMSS /opt/ai-health/ai-health-backend

# 启动服务
systemctl start ai-health-backend
```

## 安全建议

1. **防火墙配置**
   - 只开放必要端口（22, 80, 443）
   - 使用强密码
   - 定期更新系统

2. **SSL证书**
   - 使用Let's Encrypt自动续期
   - 定期检查证书状态
   - 配置HSTS安全头

3. **应用安全**
   - 定期更新应用
   - 监控异常访问
   - 备份重要数据

4. **数据库安全**
   - 使用强密码
   - 限制数据库访问IP
   - 定期备份数据

## 备份策略

### 自动备份
- 应用代码：每次更新时自动备份
- 配置文件：部署时备份
- 数据库：建议配置定时备份

### 手动备份
```bash
# 备份应用
cp -r /opt/ai-health /backup/ai-health-$(date +%Y%m%d)

# 备份数据库
mysqldump -u root -p myai_db > /backup/myai_db-$(date +%Y%m%d).sql

# 备份配置文件
cp /opt/ai-health/config/.env /backup/env-$(date +%Y%m%d)
```

## 联系支持

如果在部署过程中遇到问题，请：
1. 查看相关日志文件
2. 检查配置文件
3. 确认网络和防火墙设置
4. 联系技术支持

---

**注意**: 请确保在生产环境中使用前充分测试所有配置。 