#!/usr/bin/env node

// API配置检查脚本
const path = require('path');

console.log('🔍 检查前端API配置...\n');

try {
  // 读取API配置
  const apiConfigPath = path.join(__dirname, 'config', 'api.js');
  const fs = require('fs');
  const content = fs.readFileSync(apiConfigPath, 'utf8');
  
  // 提取配置信息
  const envMatch = content.match(/const env = '(\w+)'/);
  const devUrlMatch = content.match(/development:\s*{\s*baseURL:\s*'([^']+)'/);
  const prodUrlMatch = content.match(/production:\s*{\s*baseURL:\s*'([^']+)'/);
  
  if (envMatch && devUrlMatch && prodUrlMatch) {
    const currentEnv = envMatch[1];
    const devUrl = devUrlMatch[1];
    const prodUrl = prodUrlMatch[1];
    
    console.log('📊 配置信息:');
    console.log(`   当前环境: ${currentEnv}`);
    console.log(`   开发环境API: ${devUrl}`);
    console.log(`   生产环境API: ${prodUrl}`);
    console.log('');
    
    const currentUrl = currentEnv === 'development' ? devUrl : prodUrl;
    console.log(`✅ 当前使用的API地址: ${currentUrl}`);
    
    // 验证API连接
    console.log('\n🌐 测试API连接...');
    
    const http = require('http');
    const url = require('url');
    const apiUrl = url.parse(currentUrl);
    
    const options = {
      hostname: apiUrl.hostname,
      port: apiUrl.port || 80,
      path: '/',
      method: 'GET',
      timeout: 5000
    };
    
    const req = http.request(options, (res) => {
      console.log(`✅ API连接成功! 状态码: ${res.statusCode}`);
    });
    
    req.on('error', (error) => {
      console.log(`❌ API连接失败: ${error.message}`);
    });
    
    req.on('timeout', () => {
      console.log('⏰ API连接超时');
      req.destroy();
    });
    
    req.end();
    
  } else {
    console.log('❌ 无法解析API配置文件');
  }
  
} catch (error) {
  console.error('❌ 错误:', error.message);
} 