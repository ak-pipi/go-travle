#!/bin/bash

# 修复后的完整流式响应测试
# 设置代理
export HTTP_PROXY=http://127.0.0.1:10887
export HTTPS_PROXY=http://127.0.0.1:10887

echo "🚀 修复后的AI旅行规划流式测试"
echo "=================================="

# 步骤1: 初始化会话 
echo "📋 步骤1: 初始化旅行需求"
echo "------------------------"

INIT_RESPONSE=$(curl -s -X POST "http://localhost:8000/api/v1/travel/init-requirements" \
  -H "Content-Type: application/json" \
  -d "{
    \"user_input\": \"我想和家人去云南大理、丽江旅行5天，希望体验古城文化、自然风光和当地美食，预算8000元\"
  }")

echo "初始化响应:"
echo "$INIT_RESPONSE" | jq '.'

# 提取真实的会话ID
SESSION_ID=$(echo "$INIT_RESPONSE" | jq -r '.data.session_id')
echo ""
echo "📝 提取的会话ID: $SESSION_ID"

# 检查初始化是否成功
if echo "$INIT_RESPONSE" | jq -e '.code == 200' > /dev/null; then
    echo "✅ 初始化成功"
else
    echo "❌ 初始化失败"
    exit 1
fi

# 步骤2: 总结需求（预览模式）
echo ""
echo "📋 步骤2: 总结需求（预览模式）"
echo "----------------------------"

SUMMARIZE_RESPONSE=$(curl -s -X POST "http://localhost:8000/api/v1/travel/summarize-requirements" \
  -H "Content-Type: application/json" \
  -d "{
    \"session_id\": \"$SESSION_ID\",
    \"question_answers\": [
      {\"question\": \"请问您的出发城市是哪里？\", \"answer\": \"北京\"},
      {\"question\": \"请问您希望旅程的具体出发日期是哪一天？\", \"answer\": \"2024年4月中旬\"},
      {\"question\": \"请问您和家人共有多少人？\", \"answer\": \"3人（2大1小）\"},
      {\"question\": \"您对住宿有什么偏好吗？\", \"answer\": \"古城内特色客栈，体验当地文化\"}
    ]
  }")

echo "需求总结响应:"
echo "$SUMMARIZE_RESPONSE" | jq '.'

# 检查总结是否成功
if echo "$SUMMARIZE_RESPONSE" | jq -e '.code == 200' > /dev/null; then
    echo "✅ 需求总结成功"
    
    # 提取用户可编辑的描述
    SUMMARY_DESCRIPTION=$(echo "$SUMMARIZE_RESPONSE" | jq -r '.data.summary_description // "云南大理丽江5天深度文化体验之旅"')
    echo ""
    echo "📝 AI生成的描述（用户可编辑）:"
    echo "$SUMMARY_DESCRIPTION"
else
    echo "❌ 需求总结失败"
    exit 1
fi

# 步骤3: 开始流式规划（使用最终确认的描述）
echo ""
echo "🌊 步骤3: 开始流式规划（启用思考过程）"
echo "========================================"

FINAL_DESCRIPTION="云南大理丽江5天深度文化体验之旅，预算8000元。行程包含：大理古城、洱海、丽江古城、玉龙雪山等景点，体验纳西族和白族文化，品尝过桥米线、鲜花饼等当地美食，住宿选择古城内特色客栈，注重文化体验和自然风光相结合。"

echo "📄 最终确认描述: $FINAL_DESCRIPTION"
echo "📝 使用会话ID: $SESSION_ID"
echo ""
echo "🎬 开始流式响应..."
echo "==================="

# 流式响应测试
curl -X POST "http://localhost:8000/api/v1/travel/start-planning" \
  -H "Content-Type: application/json" \
  -H "Accept: text/event-stream" \
  -H "Cache-Control: no-cache" \
  -d "{
    \"session_id\": \"$SESSION_ID\",
    \"final_description\": \"$FINAL_DESCRIPTION\",
    \"enable_streaming\": true,
    \"enable_thinking\": true,
    \"planning_depth\": \"detailed\"
  }" \
  --no-buffer

echo ""
echo ""
echo "✅ 完整流式测试完成"