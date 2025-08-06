#!/usr/bin/env node

// 环境切换脚本
// 用法: node switch-env.js [development|production]

const fs = require('fs');
const path = require('path');

const args = process.argv.slice(2);
const targetEnv = args[0];

if (!targetEnv || !['development', 'production'].includes(targetEnv)) {
  console.log('使用方法: node switch-env.js [development|production]');
  console.log('');
  console.log('示例:');
  console.log('  node switch-env.js development  # 切换到开发环境');
  console.log('  node switch-env.js production   # 切换到生产环境');
  process.exit(1);
}

const configPath = path.join(__dirname, 'config', 'api.js');

try {
  let content = fs.readFileSync(configPath, 'utf8');
  
  // 查找当前环境配置行
  const envRegex = /const env = '(development|production)'/;
  const currentMatch = content.match(envRegex);
  
  if (currentMatch) {
    const currentEnv = currentMatch[1];
    
    if (currentEnv === targetEnv) {
      console.log(`✅ 已经是 ${targetEnv} 环境，无需切换`);
    } else {
      // 替换环境配置
      const newContent = content.replace(
        envRegex,
        `const env = '${targetEnv}'`
      );
      
      fs.writeFileSync(configPath, newContent, 'utf8');
      console.log(`✅ 成功切换到 ${targetEnv} 环境`);
      
      // 显示当前API地址
      if (targetEnv === 'development') {
        console.log('📍 API地址: http://localhost:8080');
      } else {
        console.log('📍 API地址: http://121.40.185.65:8080');
      }
    }
  } else {
    console.log('❌ 无法找到环境配置行');
  }
} catch (error) {
  console.error('❌ 错误:', error.message);
} 