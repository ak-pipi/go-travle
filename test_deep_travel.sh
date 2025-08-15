#!/bin/bash

echo "🚀 开始测试深度旅行接口（DeepSeek优先）"
echo "=========================================="

# 设置超时时间
TIMEOUT=300

echo "1️⃣ 测试深度旅行初始化接口..."
INIT_RESPONSE=$(curl -s -X POST "http://localhost:8000/api/v1/deep-travel/init" \
  -H "Content-Type: application/json" \
  -d '{
    "user_input": "我想去杭州旅游4天，预算5000元，喜欢西湖美景和茶文化",
    "personalization_level": "detailed"
  }' --max-time $TIMEOUT)

if [ $? -eq 0 ]; then
    echo "✅ 初始化接口调用成功"
    PLAN_ID=$(echo $INIT_RESPONSE | jq -r '.data.plan_id' 2>/dev/null)
    if [ "$PLAN_ID" != "null" ] && [ "$PLAN_ID" != "" ]; then
        echo "📋 计划ID: $PLAN_ID"
        
        echo ""
        echo "2️⃣ 测试深度旅行交互接口..."
        INTERACT_RESPONSE=$(curl -s -X POST "http://localhost:8000/api/v1/deep-travel/interact" \
          -H "Content-Type: application/json" \
          -d "{
            \"plan_id\": \"$PLAN_ID\",
            \"responses\": [
              {
                \"question_id\": \"travel_style\",
                \"answer\": \"舒适型，希望住宿环境好一些，交通便利\"
              },
              {
                \"question_id\": \"budget_allocation\",
                \"answer\": \"住宿2000元，餐饮1500元，交通和门票1000元，其他500元\"
              }
            ]
          }" --max-time $TIMEOUT)
        
        if [ $? -eq 0 ]; then
            echo "✅ 交互接口调用成功"
            
            echo ""
            echo "3️⃣ 测试计划状态查询接口..."
            STATUS_RESPONSE=$(curl -s -X GET "http://localhost:8000/api/v1/deep-travel/$PLAN_ID/status" \
              --max-time 30)
            
            if [ $? -eq 0 ]; then
                echo "✅ 状态查询接口调用成功"
                STATUS=$(echo $STATUS_RESPONSE | jq -r '.data.status' 2>/dev/null)
                PROGRESS=$(echo $STATUS_RESPONSE | jq -r '.data.progress' 2>/dev/null)
                echo "📊 计划状态: $STATUS, 进度: $PROGRESS%"
                
                echo ""
                echo "4️⃣ 测试完整计划获取接口..."
                PLAN_RESPONSE=$(curl -s -X GET "http://localhost:8000/api/v1/deep-travel/$PLAN_ID" \
                  --max-time 30)
                
                if [ $? -eq 0 ]; then
                    echo "✅ 计划获取接口调用成功"
                    echo "🎯 所有核心接口测试完成！"
                else
                    echo "❌ 计划获取接口调用失败"
                fi
            else
                echo "❌ 状态查询接口调用失败"
            fi
        else
            echo "❌ 交互接口调用失败"
        fi
    else
        echo "❌ 无法获取计划ID"
        echo "响应内容: $INIT_RESPONSE"
    fi
else
    echo "❌ 初始化接口调用失败"
    echo "请检查服务器状态和网络连接"
fi

echo ""
echo "=========================================="
echo "🏁 测试完成" 