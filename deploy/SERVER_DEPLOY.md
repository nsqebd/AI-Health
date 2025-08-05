# 服务器部署指南

## 快速部署步骤

### 1. 通过跳板机访问服务器

按照公司提供的JumpServer跳板机教程访问服务器。

### 2. 拉取代码

```bash
# 克隆代码仓库
git clone <仓库地址>
cd ai-health
```

### 3. 配置环境变量

```bash
# 复制生产环境配置
cp deploy/env.prod backend/.env
```

### 4. 安装依赖

```bash
# 进入后端目录
cd backend

# 下载Go依赖
go mod download
```

### 5. 创建日志目录

```bash
# 创建日志目录
sudo mkdir -p /var/log/ai-health
sudo chmod 755 /var/log/ai-health
```

### 6. 构建并启动服务

```bash
# 构建应用
go build -o ai-health-server ./cmd/server

# 启动服务
./ai-health-server
```

### 7. 后台运行（推荐）

```bash
# 使用nohup后台运行
nohup ./ai-health-server > /var/log/ai-health/app.log 2>&1 &

# 查看进程
ps aux | grep ai-health-server

# 查看日志
tail -f /var/log/ai-health/app.log
```

### 8. 使用systemd服务（可选）

创建服务文件 `/etc/systemd/system/ai-health.service`:

```ini
[Unit]
Description=AI Health Backend Service
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=/path/to/ai-health/backend
Environment=PORT=9000
Environment=GIN_MODE=release
ExecStart=/path/to/ai-health/backend/ai-health-server
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

启动服务：
```bash
sudo systemctl daemon-reload
sudo systemctl enable ai-health
sudo systemctl start ai-health
sudo systemctl status ai-health
```

## 验证部署

### 1. 检查服务状态

```bash
# 检查端口是否监听
netstat -tlnp | grep 9000

# 检查进程
ps aux | grep ai-health-server
```

### 2. 测试API

```bash
# 健康检查
curl http://localhost:9000/api/v1/health

# 根路径
curl http://localhost:9000/
```

### 3. 检查日志

```bash
# 查看应用日志
tail -f /var/log/ai-health/app.log

# 查看系统日志
journalctl -u ai-health -f
```

## 域名配置

服务启动后，通过以下地址访问：

- **主域名**: https://libiyi-sc.wepie.com
- **API地址**: https://libiyi-sc.wepie.com/api/v1
- **健康检查**: https://libiyi-sc.wepie.com/api/v1/health

## 故障排查

### 1. 服务无法启动

```bash
# 检查Go环境
go version

# 检查依赖
go mod tidy

# 检查端口占用
netstat -tlnp | grep 9000
```

### 2. 数据库连接失败

```bash
# 测试数据库连接
mysql -h pc-bp13v2788pv3fa00d.rwlb.rds.aliyuncs.com -u libiyi -p libiyi
```

### 3. 查看详细错误

```bash
# 查看应用日志
tail -f /var/log/ai-health/app.log

# 查看系统日志
journalctl -u ai-health -n 50
```

## 更新部署

```bash
# 拉取最新代码
git pull

# 重新构建
go build -o ai-health-server ./cmd/server

# 重启服务
sudo systemctl restart ai-health
# 或者
pkill ai-health-server
nohup ./ai-health-server > /var/log/ai-health/app.log 2>&1 &
```

## 联系信息

- **运维**: 武宜帅
- **WebSocket/WSS协议**: 联系运维配置
- **静态页面/其他端口**: 联系运维新增域名配置 