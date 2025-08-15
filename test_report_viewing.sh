#!/bin/bash

echo "📊 测试报告查看功能"
echo "===================="

PLAN_ID="deep_plan_1754550252174006000"
REPORT_ID="report_1754551941194694000"

echo "1️⃣ 检查计划状态..."
curl -s "http://localhost:8000/api/v1/deep-travel/$PLAN_ID/status" | jq '.data | {status, progress, report_id}'

echo ""
echo "2️⃣ 查看报告列表..."
curl -s "http://localhost:8000/api/v1/deep-travel/$PLAN_ID/reports" | jq '.data'

echo ""
echo "3️⃣ 查看具体报告内容..."
curl -s "http://localhost:8000/api/v1/deep-travel/report/$REPORT_ID" | jq '.data | {report_id, title, status, content_type, created_at}'

echo ""
echo "4️⃣ 查看完整计划详情（包含报告信息）..."
curl -s "http://localhost:8000/api/v1/deep-travel/$PLAN_ID" | jq '.data | {plan_id, status, report_id, report_content: (.report_content | length)}'

echo ""
echo "===================="
echo "🏁 测试完成" 