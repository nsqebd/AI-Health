# AI健康助手部署指南

## 部署信息

### 域名和端口
- **域名**: `libiyi-sc.wepie.com`
- **程序端口**: `9000`
- **访问地址**: `https://libiyi-sc.wepie.com`

### 服务器环境
- **Go版本**: 1.24.5
- **Python版本**: 3.12.11
- **数据库**: MySQL 8.0

### 数据库连接
- **内网地址**: `pc-bp13v2788pv3fa00d.rwlb.rds.aliyuncs.com:3306`
- **库名**: `libiyi`
- **账号**: `libiyi`
- **密码**: `a!T6MsnUwPNLL&z8`

## 部署步骤

### 1. 环境准备

确保服务器已安装以下软件：
- Docker
- Docker Compose
- Git

### 2. 代码拉取

```bash
# 通过跳板机访问服务器
# 拉取代码
git clone <仓库地址>
cd ai-health
```

### 3. 配置SSL证书

将SSL证书文件放置在 `deploy/ssl/` 目录下：
- `cert.pem` - SSL证书
- `key.pem` - SSL私钥

如果没有证书，部署脚本会自动生成自签名证书（仅用于测试）。

### 4. 执行部署

```bash
cd deploy
./deploy.sh
```

### 5. 验证部署

部署完成后，访问以下地址验证：

- **主页面**: https://libiyi-sc.wepie.com
- **API健康检查**: https://libiyi-sc.wepie.com/api/v1/health
- **API文档**: https://libiyi-sc.wepie.com/api/v1

## 服务管理

### 查看服务状态
```bash
docker-compose ps
```

### 查看日志
```bash
# 查看所有服务日志
docker-compose logs

# 查看特定服务日志
docker-compose logs ai-health-backend
docker-compose logs nginx
docker-compose logs redis
```

### 重启服务
```bash
# 重启所有服务
docker-compose restart

# 重启特定服务
docker-compose restart ai-health-backend
```

### 停止服务
```bash
docker-compose down
```

### 更新部署
```bash
# 拉取最新代码
git pull

# 重新部署
./deploy.sh
```

## 配置文件说明

### config.prod.yaml
生产环境配置文件，包含：
- 数据库连接信息
- Redis配置
- AI服务配置
- 域名配置
- 日志配置
- 安全配置

### nginx.conf
Nginx反向代理配置，包含：
- SSL配置
- API代理
- WebSocket支持
- 安全头设置
- Gzip压缩

### docker-compose.yml
Docker Compose编排文件，包含：
- 后端服务
- Redis服务
- Nginx服务
- 网络配置
- 数据卷配置

## 故障排查

### 1. 服务无法启动
```bash
# 查看详细错误日志
docker-compose logs ai-health-backend

# 检查端口占用
netstat -tlnp | grep 9000
```

### 2. 数据库连接失败
- 检查数据库连接信息是否正确
- 确认网络连通性
- 检查防火墙设置

### 3. SSL证书问题
- 确认证书文件存在且有效
- 检查证书域名是否匹配
- 联系运维获取正确的SSL证书

### 4. 域名无法访问
- 确认DNS解析正确
- 检查Nginx配置
- 联系运维确认域名配置

## 联系信息

- **运维**: 武宜帅
- **WebSocket/WSS协议**: 联系运维配置
- **静态页面/其他端口**: 联系运维新增域名配置

## 注意事项

1. **安全**: 生产环境请使用正式的SSL证书
2. **备份**: 定期备份数据库和配置文件
3. **监控**: 建议配置应用监控和告警
4. **日志**: 定期清理日志文件，避免磁盘空间不足
5. **更新**: 定期更新依赖包和安全补丁 