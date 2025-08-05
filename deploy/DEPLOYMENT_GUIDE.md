# AI健康助手完整部署指南

## 部署信息

### 域名和端口
- **域名**: `libiyi-sc.wepie.com`
- **程序端口**: `9000`
- **Redis端口**: `6379`
- **访问地址**: `https://libiyi-sc.wepie.com`

### 服务器环境
- **Go版本**: 1.24.5 (服务器) / 1.23.11 (本地)
- **Python版本**: 3.12.11
- **数据库**: MySQL 8.0
- **缓存**: Redis 7.x

### 数据库连接
- **内网地址**: `pc-bp13v2788pv3fa00d.rwlb.rds.aliyuncs.com:3306`
- **库名**: `libiyi`
- **账号**: `libiyi`
- **密码**: `a!T6MsnUwPNLL&z8`

## 部署方案选择

### 方案一：Docker部署（推荐）

如果服务器支持Docker，推荐使用此方案：

```bash
# 1. 通过跳板机访问服务器
# 2. 拉取代码
git clone <仓库地址>
cd ai-health

# 3. 进入部署目录
cd deploy

# 4. 执行Docker部署
./deploy-with-redis.sh
```

### 方案二：直接部署

如果服务器不支持Docker或需要直接部署：

```bash
# 1. 通过跳板机访问服务器
# 2. 拉取代码
git clone <仓库地址>
cd ai-health

# 3. 进入部署目录
cd deploy

# 4. 执行直接部署
./deploy-server.sh
```

## 详细部署步骤

### Docker部署步骤

1. **环境准备**
   ```bash
   # 检查Docker
   docker --version
   docker-compose --version
   ```

2. **配置SSL证书**
   ```bash
   # 将SSL证书文件放置在 deploy/ssl/ 目录下
   # - cert.pem (SSL证书)
   # - key.pem (SSL私钥)
   ```

3. **执行部署**
   ```bash
   ./deploy-with-redis.sh
   ```

4. **验证部署**
   ```bash
   # 检查服务状态
   docker-compose -f docker-compose-with-redis.yml ps
   
   # 检查Redis
   docker exec ai-health-redis redis-cli ping
   
   # 检查API
   curl http://localhost:9000/api/v1/health
   ```

### 直接部署步骤

1. **安装Redis**
   ```bash
   # 自动安装Redis
   ./install-redis.sh
   
   # 或手动安装
   # Ubuntu/Debian: sudo apt-get install redis-server
   # CentOS/RHEL: sudo yum install redis
   ```

2. **配置环境**
   ```bash
   # 复制环境变量
   cp deploy/env.prod backend/.env
   ```

3. **构建应用**
   ```bash
   cd backend
   go mod download
   go build -o ai-health-server ./cmd/server
   ```

4. **启动服务**
   ```bash
   # 使用systemd服务
   sudo systemctl enable ai-health
   sudo systemctl start ai-health
   
   # 或直接运行
   nohup ./ai-health-server > /var/log/ai-health/app.log 2>&1 &
   ```

## 服务管理

### Docker服务管理

```bash
# 查看服务状态
docker-compose -f docker-compose-with-redis.yml ps

# 查看日志
docker-compose -f docker-compose-with-redis.yml logs

# 重启服务
docker-compose -f docker-compose-with-redis.yml restart

# 停止服务
docker-compose -f docker-compose-with-redis.yml down

# 更新部署
git pull
./deploy-with-redis.sh
```

### 直接部署服务管理

```bash
# 查看服务状态
sudo systemctl status ai-health

# 查看日志
sudo journalctl -u ai-health -f
tail -f /var/log/ai-health/app.log

# 重启服务
sudo systemctl restart ai-health

# 停止服务
sudo systemctl stop ai-health

# 更新部署
git pull
cd deploy
./deploy-server.sh
```

## 验证部署

### 1. 服务状态检查

```bash
# 检查端口监听
netstat -tlnp | grep 9000

# 检查进程
ps aux | grep ai-health-server

# 检查Redis
redis-cli ping
```

### 2. API测试

```bash
# 健康检查
curl http://localhost:9000/api/v1/health

# 根路径
curl http://localhost:9000/

# 带域名访问
curl https://libiyi-sc.wepie.com/api/v1/health
```

### 3. 日志检查

```bash
# 应用日志
tail -f /var/log/ai-health/app.log

# 系统日志
sudo journalctl -u ai-health -f

# Docker日志
docker-compose -f docker-compose-with-redis.yml logs -f
```

## 故障排查

### 1. 服务无法启动

```bash
# 检查Go环境
go version

# 检查依赖
go mod tidy

# 检查端口占用
netstat -tlnp | grep 9000

# 检查日志
tail -f /var/log/ai-health/app.log
```

### 2. 数据库连接失败

```bash
# 测试数据库连接
mysql -h pc-bp13v2788pv3fa00d.rwlb.rds.aliyuncs.com -u libiyi -p libiyi

# 检查网络连通性
ping pc-bp13v2788pv3fa00d.rwlb.rds.aliyuncs.com
```

### 3. Redis连接失败

```bash
# 检查Redis服务状态
sudo systemctl status redis
sudo systemctl status redis-server

# 测试Redis连接
redis-cli ping

# 检查Redis配置
cat /etc/redis/redis.conf
```

### 4. 域名无法访问

```bash
# 检查DNS解析
nslookup libiyi-sc.wepie.com

# 检查防火墙
sudo iptables -L

# 联系运维确认域名配置
```

## 性能优化

### 1. Redis优化

```bash
# 编辑Redis配置
sudo vim /etc/redis/redis.conf

# 主要配置项
maxmemory 256mb
maxmemory-policy allkeys-lru
save 900 1
save 300 10
save 60 10000
```

### 2. 应用优化

```bash
# 调整Go环境变量
export GOMAXPROCS=4
export GOGC=100

# 调整数据库连接池
# 在代码中设置合适的连接池参数
```

## 监控和维护

### 1. 日志轮转

```bash
# 配置logrotate
sudo tee /etc/logrotate.d/ai-health > /dev/null <<EOF
/var/log/ai-health/*.log {
    daily
    missingok
    rotate 30
    compress
    delaycompress
    notifempty
    create 644 root root
}
EOF
```

### 2. 备份策略

```bash
# 数据库备份
mysqldump -h pc-bp13v2788pv3fa00d.rwlb.rds.aliyuncs.com -u libiyi -p libiyi > backup.sql

# Redis备份
redis-cli BGSAVE
```

## 联系信息

- **运维**: 武宜帅
- **WebSocket/WSS协议**: 联系运维配置
- **静态页面/其他端口**: 联系运维新增域名配置

## 注意事项

1. **Go版本兼容性**: 本地1.23.11，服务器1.24.5，通常兼容
2. **Redis必需**: 应用依赖Redis缓存，必须安装
3. **SSL证书**: 生产环境请使用正式SSL证书
4. **安全**: 定期更新依赖包和安全补丁
5. **监控**: 建议配置应用监控和告警
6. **备份**: 定期备份数据库和配置文件 