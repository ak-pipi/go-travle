# AI旅行计划定制智能体 - 接口使用说明

## 📋 功能概述

AI旅行计划定制智能体是基于Google Gemini AI的智能旅行规划系统。目前已实现**接口1：需求初始化接口**，用户只需输入自然语言描述的旅行需求，AI会自动解析并生成个性化问题。

## 🚀 已实现功能

### 1. 需求初始化接口

**接口地址**: `POST /api/v1/travel/init-requirements`

#### 功能特点
- ✅ **自然语言解析**: 用户用自然语言描述旅行需求
- ✅ **智能信息提取**: AI自动提取出发地、目的地、时间、预算等信息
- ✅ **个性化问题生成**: 基于用户需求动态生成5-8个针对性问题
- ✅ **思考过程展示**: 支持查看AI的分析思考过程
- ✅ **数据持久化**: 会话信息自动保存到数据库

#### 请求示例

```bash
curl -X POST "http://localhost:8000/api/v1/travel/init-requirements" \
  -H "Content-Type: application/json" \
  -d '{
    "user_input": "我想和女朋友从北京去云南大理玩一周，5月1号出发，预算大概七八千块钱，希望能体验当地的白族文化，住一些有特色的民宿，品尝地道美食，节奏不要太紧张，想拍一些好看的照片。",
    "enable_thinking": true,
    "thinking_detail_level": "detailed"
  }'
```

#### 响应示例

```json
{
  "code": 200,
  "msg": "success",
  "data": {
    "session_id": "travel_session_abc12345",
    "user_input": "我想和女朋友从北京去云南大理玩一周...",
    "thinking_process": {
      "analysis_steps": [
        {
          "step": "text_parsing",
          "thought": "🔍 正在解析用户输入的自然语言...",
          "details": "识别到关键信息：出发地(北京)、目的地(大理)、时间(5月1号、一周)、人员(女朋友，情侣关系)、预算(七八千)、兴趣点(白族文化、特色民宿、地道美食、拍照)、节奏偏好(不紧张)",
          "extracted_keywords": ["北京", "大理", "一周", "女朋友", "七八千", "白族文化", "特色民宿", "地道美食", "拍照", "轻松"]
        }
      ],
      "reasoning_summary": "基于用户的自然语言描述，我识别出这是一次情侣文化体验之旅..."
    },
    "extracted_info": {
      "departure": "北京",
      "destination": "云南大理",
      "start_date": "2024-05-01",
      "duration": "7天",
      "travelers_count": 2,
      "relationship": "情侣",
      "budget_range": "7000-8000",
      "interests": ["白族文化", "特色民宿", "地道美食", "摄影"],
      "travel_pace": "轻松休闲",
      "confidence_score": 0.95
    },
    "questions": [
      {
        "question_id": "q1",
        "question_text": "🏨 您提到想住特色民宿，更偏好哪种风格的民宿？",
        "question_type": "single_choice",
        "options": [
          {"value": "traditional_bai", "label": "🏛️ 传统白族建筑风格"},
          {"value": "modern_boutique", "label": "🎨 现代精品设计民宿"},
          {"value": "lakeside_view", "label": "🌊 洱海景观民宿"}
        ],
        "allow_custom": true,
        "required": true,
        "reason": "基于用户提到的'特色民宿'需求生成"
      }
    ],
    "estimated_completion_time": "5-8分钟",
    "ai_analysis": "基于您的描述，我提取了您的核心需求：情侣大理7天游、预算7-8千、文化体验+摄影+轻松节奏。"
  }
}
```

## 🛠️ 技术实现

### 数据模型
- **TravelSession**: 旅行会话表，存储完整的对话流程
- **TravelQuestionTemplate**: 问题模板表
- **TravelPlanCache**: 计划缓存表

### AI功能
- **智能解析**: 使用Gemini AI解析自然语言输入
- **思考过程**: 支持展示AI的详细分析思考步骤
- **个性化生成**: 基于目的地特色动态生成问题

### 数据持久化
- 自动保存会话信息到MySQL数据库
- 支持后续的会话恢复和状态管理

## 🧪 测试方法

### 1. 启动服务
```bash
# 编译项目
go build -o main .

# 启动服务
./main
```

### 2. 运行测试脚本
```bash
# 使用提供的测试脚本
./test_travel_api.sh
```

### 3. 手动测试
```bash
curl -X POST "http://localhost:8000/api/v1/travel/init-requirements" \
  -H "Content-Type: application/json" \
  -d '{
    "user_input": "我想带父母去西安玩3天，他们年纪大了走不动，主要想看历史文化",
    "enable_thinking": true
  }'
```

## 📝 使用示例

### 示例1: 情侣文化之旅
```json
{
  "user_input": "我想和女朋友从北京去云南大理玩一周，5月1号出发，预算大概七八千块钱，希望能体验当地的白族文化，住一些有特色的民宿，品尝地道美食，节奏不要太紧张，想拍一些好看的照片。"
}
```

### 示例2: 老年人友好旅行
```json
{
  "user_input": "我想带父母去西安玩3天，他们年纪大了走不动，主要想看历史文化，住的地方要方便，交通要便利，不要太累。"
}
```

### 示例3: 闺蜜度假游
```json
{
  "user_input": "和闺蜜去三亚度假一周，想住海边酒店，做SPA，拍美照，预算一万左右，要轻松愉快的那种。"
}
```

## 🔄 AI问题生成逻辑

AI会根据用户输入的关键词动态生成问题：

- **"特色民宿"** → 住宿风格细化问题
- **"地道美食"** → 当地特色美食问题  
- **"文化体验"** → 文化活动类型问题
- **"拍照"** → 摄影场景偏好问题
- **"轻松节奏"** → 活动强度问题
- **目的地特点** → 交通方式问题

## 🎯 下一步计划

- [ ] **接口2**: 需求总结接口 (`POST /api/v1/travel/summarize-requirements`)
- [ ] **接口3**: 开始定制接口 (`POST /api/v1/travel/start-planning`)
- [ ] **流式响应**: 支持实时返回AI思考过程
- [ ] **多语言支持**: 支持英文等其他语言输入
- [ ] **更多目的地**: 扩展到全国各个旅游城市

## ⚠️ 注意事项

1. **Gemini API配置**: 确保在 `conf/gemini.ini` 中配置了有效的API密钥
2. **数据库连接**: 确保MySQL数据库连接正常
3. **思考模式**: 启用思考模式可能会增加响应时间，但能看到AI的分析过程
4. **网络要求**: 需要能访问Google Gemini API

## 📞 技术支持

如有问题请查看：
- 服务器日志：查看详细的执行过程
- 数据库表：检查数据是否正确保存
- API响应：确认返回的JSON格式是否正确