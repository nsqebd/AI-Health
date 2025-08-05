#!/usr/bin/env python3
# -*- coding: utf-8 -*-

"""
Webhook服务器
接收GitLab推送通知并自动部署
"""

import os
import sys
import json
import subprocess
import logging
from http.server import HTTPServer, BaseHTTPRequestHandler
from urllib.parse import urlparse, parse_qs

# 配置
WEBHOOK_PORT = 8088
WEBHOOK_SECRET = "your-webhook-secret"  # 请修改为您的密钥
DEPLOY_SCRIPT = "/opt/ai-health/deploy/webhook-deploy.sh"

# 日志配置
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(levelname)s - %(message)s',
    handlers=[
        logging.FileHandler('/var/log/webhook-server.log'),
        logging.StreamHandler()
    ]
)

class WebhookHandler(BaseHTTPRequestHandler):
    def do_POST(self):
        """处理POST请求"""
        try:
            # 获取请求内容
            content_length = int(self.headers.get('Content-Length', 0))
            post_data = self.rfile.read(content_length)
            
            # 解析JSON数据
            payload = json.loads(post_data.decode('utf-8'))
            
            # 记录请求
            logging.info(f"收到webhook请求: {self.path}")
            logging.info(f"请求头: {dict(self.headers)}")
            
            # 验证请求（可选）
            if not self.verify_webhook(payload):
                self.send_error(401, "Unauthorized")
                return
            
            # 检查是否是push事件
            if self.is_push_event(payload):
                logging.info("检测到push事件，开始自动部署")
                
                # 执行部署脚本
                self.trigger_deployment()
                
                # 返回成功响应
                self.send_response(200)
                self.send_header('Content-type', 'application/json')
                self.end_headers()
                response = {"status": "success", "message": "Deployment triggered"}
                self.wfile.write(json.dumps(response).encode())
            else:
                # 不是push事件，忽略
                self.send_response(200)
                self.send_header('Content-type', 'application/json')
                self.end_headers()
                response = {"status": "ignored", "message": "Not a push event"}
                self.wfile.write(json.dumps(response).encode())
                
        except Exception as e:
            logging.error(f"处理webhook请求时出错: {e}")
            self.send_error(500, "Internal Server Error")
    
    def do_GET(self):
        """处理GET请求（健康检查）"""
        self.send_response(200)
        self.send_header('Content-type', 'text/plain')
        self.end_headers()
        self.wfile.write(b"Webhook server is running")
    
    def verify_webhook(self, payload):
        """验证webhook请求（可选）"""
        # 这里可以添加验证逻辑，比如检查token等
        return True
    
    def is_push_event(self, payload):
        """检查是否是push事件"""
        try:
            # GitLab webhook格式
            if 'object_kind' in payload and payload['object_kind'] == 'push':
                return True
            
            # GitHub webhook格式
            if 'ref' in payload and payload.get('ref', '').startswith('refs/heads/'):
                return True
                
            return False
        except:
            return False
    
    def trigger_deployment(self):
        """触发部署"""
        try:
            logging.info("开始执行部署脚本")
            
            # 执行部署脚本
            result = subprocess.run(
                [DEPLOY_SCRIPT],
                capture_output=True,
                text=True,
                timeout=300  # 5分钟超时
            )
            
            if result.returncode == 0:
                logging.info("部署脚本执行成功")
                logging.info(f"输出: {result.stdout}")
            else:
                logging.error("部署脚本执行失败")
                logging.error(f"错误: {result.stderr}")
                
        except subprocess.TimeoutExpired:
            logging.error("部署脚本执行超时")
        except Exception as e:
            logging.error(f"执行部署脚本时出错: {e}")
    
    def log_message(self, format, *args):
        """重写日志方法"""
        logging.info(f"{self.address_string()} - {format % args}")

def main():
    """启动webhook服务器"""
    try:
        # 创建服务器
        server = HTTPServer(('0.0.0.0', WEBHOOK_PORT), WebhookHandler)
        
        logging.info(f"Webhook服务器启动在端口 {WEBHOOK_PORT}")
        logging.info(f"部署脚本路径: {DEPLOY_SCRIPT}")
        logging.info("按 Ctrl+C 停止服务器")
        
        # 启动服务器
        server.serve_forever()
        
    except KeyboardInterrupt:
        logging.info("收到停止信号，正在关闭服务器...")
        server.shutdown()
    except Exception as e:
        logging.error(f"启动webhook服务器时出错: {e}")
        sys.exit(1)

if __name__ == '__main__':
    main() 