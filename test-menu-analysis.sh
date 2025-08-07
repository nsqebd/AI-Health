#!/bin/bash

# 菜单分析功能测试脚本

echo "=== 菜单分析功能测试 ==="

# 设置API基础URL
API_BASE="http://localhost:8080"

# 测试用户ID
USER_ID="test_user_123"

echo "1. 测试菜单分析API..."

# 创建测试请求数据
cat > test_menu_request.json << EOF
{
  "user_id": "$USER_ID",
  "meal_type": "lunch",
  "analysis_mode": "menu",
  "diet_goal": "健康饮食",
  "allergies": "无"
}
EOF

# 发送菜单分析请求
echo "发送菜单分析请求..."
curl -X POST \
  -H "Content-Type: application/json" \
  -d @test_menu_request.json \
  "$API_BASE/api/v1/ai/analyze-diet" \
  -w "\nHTTP状态码: %{http_code}\n" \
  -o test_menu_response.json

echo "响应内容:"
cat test_menu_response.json | jq '.' 2>/dev/null || cat test_menu_response.json

echo ""
echo "2. 检查响应格式..."

# 检查响应是否成功
if grep -q '"success": true' test_menu_response.json; then
    echo "✅ API请求成功"
else
    echo "❌ API请求失败"
    exit 1
fi

# 检查必要字段是否存在
echo "检查必要字段..."

# 检查recommendations字段
if grep -q '"recommendations"' test_menu_response.json; then
    echo "✅ recommendations字段存在"
else
    echo "❌ recommendations字段缺失"
fi

# 检查nutrition字段
if grep -q '"nutrition"' test_menu_response.json; then
    echo "✅ nutrition字段存在"
else
    echo "❌ nutrition字段缺失"
fi

# 检查health_score字段
if grep -q '"health_score"' test_menu_response.json; then
    echo "✅ health_score字段存在"
else
    echo "❌ health_score字段缺失"
fi

# 检查tips字段
if grep -q '"tips"' test_menu_response.json; then
    echo "✅ tips字段存在"
else
    echo "❌ tips字段缺失"
fi

echo ""
echo "3. 清理测试文件..."
rm -f test_menu_request.json test_menu_response.json

echo "=== 测试完成 ===" 