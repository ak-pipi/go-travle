#!/bin/bash

# 设置代理环境变量
export HTTP_PROXY=http://127.0.0.1:10887
export HTTPS_PROXY=http://127.0.0.1:10887

# 测试旅行计划需求初始化接口
echo "🚀 开始测试旅行计划需求初始化接口..."
echo "🌐 代理设置: HTTP_PROXY=$HTTP_PROXY, HTTPS_PROXY=$HTTPS_PROXY"

# 服务器地址
BASE_URL="http://localhost:8000"

# 测试数据
USER_INPUT="我想和女朋友从北京去云南大理玩一周，5月1号出发，预算大概七八千块钱，希望能体验当地的白族文化，住一些有特色的民宿，品尝地道美食，节奏不要太紧张，想拍一些好看的照片。"

echo "📝 用户输入: $USER_INPUT"
echo ""

# 发送POST请求
echo "🌐 发送请求到: $BASE_URL/api/v1/travel/init-requirements"
echo ""

curl -X POST "$BASE_URL/api/v1/travel/init-requirements" \
  -H "Content-Type: application/json" \
  -d "{
    \"user_input\": \"$USER_INPUT\"
  }" \
  -w "\n状态码: %{http_code}\n响应时间: %{time_total}s\n" \
  | jq '.' 2>/dev/null || cat

echo ""
echo "✅ 测试完成！"