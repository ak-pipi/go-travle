#!/bin/bash

# 完整的流式响应测试流程
# 设置代理
export HTTP_PROXY=http://127.0.0.1:10887
export HTTPS_PROXY=http://127.0.0.1:10887

echo "🚀 完整的AI旅行规划流式测试"
echo "=================================="

# 生成唯一的会话ID
SESSION_ID="stream_test_$(date +%s)"
echo "📝 会话ID: $SESSION_ID"

# 步骤1: 初始化会话 
echo ""
echo "📋 步骤1: 初始化旅行需求"
echo "------------------------"

INIT_RESPONSE=$(curl -s -X POST "http://localhost:8000/api/v1/travel/init-requirements" \
  -H "Content-Type: application/json" \
  -d "{
    \"session_id\": \"$SESSION_ID\",
    \"user_input\": \"我想和家人去云南大理、丽江旅行5天，希望体验古城文化、自然风光和当地美食，预算8000元\"
  }")

echo "初始化响应:"
echo "$INIT_RESPONSE" | jq '.'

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

# 从初始化响应中提取问题
QUESTIONS=$(echo "$INIT_RESPONSE" | jq -r '.data.generated_questions')

SUMMARIZE_RESPONSE=$(curl -s -X POST "http://localhost:8000/api/v1/travel/summarize-requirements" \
  -H "Content-Type: application/json" \
  -d "{
    \"session_id\": \"$SESSION_ID\",
    \"question_answers\": [
      {\"question\": \"您的出行日期和天数？\", \"answer\": \"计划5天，时间灵活\"},
      {\"question\": \"预算范围是多少？\", \"answer\": \"总预算8000元左右\"},
      {\"question\": \"对住宿有什么要求？\", \"answer\": \"干净舒适的民宿或客栈，体验当地特色\"},
      {\"question\": \"有什么特殊需求吗？\", \"answer\": \"希望深度体验古城文化和自然风光\"}
    ]
  }")

echo "需求总结响应:"
echo "$SUMMARIZE_RESPONSE" | jq '.'

# 提取用户可编辑的描述
SUMMARY_DESCRIPTION=$(echo "$SUMMARIZE_RESPONSE" | jq -r '.data.summary_description // "云南大理丽江5天深度文化体验之旅，预算8000元，包含古城探索、自然风光欣赏、当地美食品尝，住宿选择特色民宿客栈。"')

echo ""
echo "📝 AI生成的描述（用户可编辑）:"
echo "$SUMMARY_DESCRIPTION"

# 步骤3: 开始流式规划（使用最终确认的描述）
echo ""
echo "🌊 步骤3: 开始流式规划（启用思考过程）"
echo "========================================"

FINAL_DESCRIPTION="云南大理丽江5天深度文化体验之旅，预算8000元。行程包含：大理古城、洱海、丽江古城、玉龙雪山等景点，体验纳西族和白族文化，品尝过桥米线、鲜花饼等当地美食，住宿选择古城内特色客栈，注重文化体验和自然风光相结合。"

echo "📄 最终确认描述: $FINAL_DESCRIPTION"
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