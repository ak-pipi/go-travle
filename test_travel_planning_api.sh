#!/bin/bash

# 测试第三个接口：开始规划旅行计划
# 设置代理
export HTTP_PROXY=http://127.0.0.1:10887
export HTTPS_PROXY=http://127.0.0.1:10887

echo "🚀 测试第三个接口：开始规划旅行计划"
echo "=================================="

# 测试数据
SESSION_ID="travel_session_7zkxpuc2"
FINAL_DESCRIPTION="本次旅行为一次为期4天、从8月16日出发的双人情侣贵州之行。核心旅行目标是深度体验贵州的民族文化，特别是对苗族文化有浓厚兴趣，并指定希望体验苗族银饰制作。除了人文探索，旅行者也期望欣赏贵州独特的自然风光，并愿意参与半天左右的户外徒步活动，实现文化与自然的完美结合。整个旅程追求中等舒适到品质享受的体验，拒绝走马观花式的紧张行程。预算范围为每人3000-8000元，体现了对住宿、交通和活动品质的较高要求。在交通方式上，虽然对公共交通持开放态度，但更倾向于包车或自驾，以确保行程的自由度和舒适度。总而言之，这是一次以苗族文化深度体验为核心，融合了自然风光、户外徒步和浪漫元素的品质之旅，重点在于过程中的舒适感、自由度与深度参与感。"

echo "📝 会话ID: $SESSION_ID"
echo "📄 最终描述长度: ${#FINAL_DESCRIPTION} 字符"
echo ""

# 测试1：非流式响应
echo "🔍 测试1：非流式响应"
echo "-------------------"

curl -X POST "http://localhost:8000/api/v1/travel/start-planning" \
  -H "Content-Type: application/json" \
  -d "{
    \"session_id\": \"$SESSION_ID\",
    \"final_description\": \"$FINAL_DESCRIPTION\",
    \"enable_streaming\": false,
    \"enable_thinking\": false,
    \"planning_depth\": \"detailed\",
    \"include_alternatives\": true
  }" | jq '.data | {session_id, plan_title, generated_at, planning_duration, plan_content_length: (.plan_content | length)}'

echo ""
echo ""

# 测试2：流式响应（带思考过程）
echo "🌊 测试2：流式响应（带思考过程）"
echo "-----------------------------"

curl -X POST "http://localhost:8000/api/v1/travel/start-planning" \
  -H "Content-Type: application/json" \
  -d "{
    \"session_id\": \"$SESSION_ID\",
    \"final_description\": \"$FINAL_DESCRIPTION\",
    \"enable_streaming\": true,
    \"enable_thinking\": true,
    \"planning_depth\": \"detailed\",
    \"include_alternatives\": true
  }"

echo ""
echo "✅ 测试完成"