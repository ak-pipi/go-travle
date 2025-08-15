#!/bin/bash

# 测试修复后的第三个接口
# 设置代理
export HTTP_PROXY=http://127.0.0.1:10887
export HTTPS_PROXY=http://127.0.0.1:10887

echo "🚀 测试修复后的旅行规划接口"
echo "=================================="

# 使用更短的描述减少网络负载
SESSION_ID="travel_session_7zkxpuc2"
FINAL_DESCRIPTION="我想和朋友去贵州旅行4天，希望体验苗族文化和自然风光，预算6000元左右。"

echo "📝 会话ID: $SESSION_ID"
echo "📄 简化描述: $FINAL_DESCRIPTION"
echo ""

# 测试非流式响应（更稳定）
echo "🔍 测试非流式响应（带重试机制）"
echo "----------------------------"

curl -X POST "http://localhost:8000/api/v1/travel/start-planning" \
  -H "Content-Type: application/json" \
  -d "{
    \"session_id\": \"$SESSION_ID\",
    \"final_description\": \"$FINAL_DESCRIPTION\",
    \"enable_streaming\": false,
    \"enable_thinking\": false,
    \"planning_depth\": \"basic\"
  }" | jq '.data | {session_id, plan_title, generated_at, planning_duration, plan_content_preview: (.plan_content | .[0:200])}'

echo ""
echo "✅ 测试完成"