#!/bin/bash

# 测试第三个接口的流式响应和思考过程
# 设置代理
export HTTP_PROXY=http://127.0.0.1:10887
export HTTPS_PROXY=http://127.0.0.1:10887

echo "🚀 测试流式响应和思考过程"
echo "=================================="

# 测试参数
SESSION_ID="travel_session_stream_test"
FINAL_DESCRIPTION="我想和家人去云南大理、丽江旅行5天，希望体验古城文化、自然风光和当地美食，预算8000元，包含住宿、交通、餐饮和景点门票。"

echo "📝 会话ID: $SESSION_ID"
echo "📄 详细描述: $FINAL_DESCRIPTION"
echo ""

echo "🌊 开始流式响应测试（启用思考过程）"
echo "----------------------------------------"

# 使用curl测试流式响应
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
  --no-buffer \
  -v

echo ""
echo "✅ 流式测试完成"