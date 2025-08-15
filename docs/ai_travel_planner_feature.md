# 🌟 AI旅行计划定制智能体功能文档

## 📋 功能概述

AI旅行计划定制智能体是一个基于Google Gemini AI的智能旅行规划系统，通过三个核心接口为用户提供个性化的旅行计划定制服务。系统能够根据用户的简单输入生成细化问题，收集详细需求，并提供专业的旅行计划方案。

## 🎯 核心功能

### 1. 🚀 需求初始化接口
**接口路径**: `POST /api/v1/travel/init-requirements`

#### 功能描述
用户输入自然语言描述的旅行需求，AI智能体自动解析并提取关键信息，然后生成一组个性化的细化问题来深入了解用户偏好。

#### 请求参数
```json
{
  "user_input": "我想和女朋友从北京去云南大理玩一周，5月1号出发，预算大概七八千块钱，希望能体验当地的白族文化，住一些有特色的民宿，品尝地道美食，节奏不要太紧张，想拍一些好看的照片。",
  "enable_thinking": true,
  "thinking_detail_level": "detailed"
}
```

#### AI解析示例
从用户输入中AI会自动提取：
- **出发地**: 北京
- **目的地**: 云南大理  
- **出发日期**: 5月1号（2024-05-01）
- **旅行时长**: 一周（7天）
- **人数关系**: 2人，情侣
- **预算范围**: 七八千（7000-8000元）
- **兴趣偏好**: 白族文化体验、特色民宿、地道美食、摄影
- **旅行节奏**: 轻松休闲

#### 响应示例
```json
{
  "code": 200,
  "msg": "success",
  "data": {
    "session_id": "travel_session_20240301_001",
    "user_input": "我想和女朋友从北京去云南大理玩一周，5月1号出发，预算大概七八千块钱，希望能体验当地的白族文化，住一些有特色的民宿，品尝地道美食，节奏不要太紧张，想拍一些好看的照片。",
    "thinking_process": {
      "analysis_steps": [
        {
          "step": "text_parsing",
          "thought": "🔍 正在解析用户输入的自然语言...",
          "details": "识别到关键信息：出发地(北京)、目的地(大理)、时间(5月1号、一周)、人员(女朋友，情侣关系)、预算(七八千)、兴趣点(白族文化、特色民宿、地道美食、拍照)、节奏偏好(不紧张)",
          "extracted_keywords": ["北京", "大理", "一周", "女朋友", "七八千", "白族文化", "特色民宿", "地道美食", "拍照", "轻松"]
        },
        {
          "step": "destination_analysis", 
          "thought": "🗺️ 分析大理旅游特色，匹配用户兴趣点...",
          "details": "大理作为文化旅游目的地，完美匹配用户的白族文化体验需求。洱海风光适合拍照，古城民宿资源丰富，白族美食独具特色。基于情侣出行和轻松节奏，需要重点关注浪漫体验和舒适度。",
          "destination_features": ["白族文化丰富", "民宿选择多样", "美食特色鲜明", "风景优美适合拍照", "节奏可控"]
        },
        {
          "step": "question_strategy",
          "thought": "💡 基于用户兴趣设计针对性问题策略...",
          "details": "用户明确提到'特色民宿'→需要细化民宿风格偏好；'白族文化'→需要了解具体文化体验方式；'地道美食'→需要确定美食类型偏好；'拍照'→需要了解摄影场景需求；'轻松节奏'→需要确定活动强度。",
          "question_categories": ["住宿风格", "文化体验", "美食偏好", "摄影需求", "节奏控制", "交通方式"]
        }
      ],
      "reasoning_summary": "基于用户的自然语言描述，我识别出这是一次情侣文化体验之旅，重点在于深度体验白族文化、享受轻松节奏、记录美好时光。生成的问题将围绕这些核心需求进行细化。"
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
          {"value": "garden_courtyard", "label": "🌸 花园庭院式民宿"},
          {"value": "lakeside_view", "label": "🌊 洱海景观民宿"},
          {"value": "custom", "label": "✏️ 其他偏好"}
        ],
        "allow_custom": true,
        "required": true,
        "reason": "基于用户提到的'特色民宿'需求生成"
      },
      {
        "question_id": "q2", 
        "question_text": "🍽️ 您想品尝地道美食，对哪些大理特色最感兴趣？",
        "question_type": "multiple_choice",
        "options": [
          {"value": "bai_cuisine", "label": "🥘 白族传统菜肴"},
          {"value": "street_snacks", "label": "🍢 古城街头小吃"},
          {"value": "erhai_fish", "label": "🐟 洱海鲜鱼料理"},
          {"value": "tea_culture", "label": "🍵 大理茶文化体验"},
          {"value": "cooking_class", "label": "👨‍🍳 学做白族菜"},
          {"value": "custom", "label": "✏️ 其他美食偏好"}
        ],
        "allow_custom": true,
        "required": false,
        "reason": "基于用户提到的'地道美食'需求生成"
      },
      {
        "question_id": "q3",
        "question_text": "🎭 您对白族文化体验有什么具体期待？",
        "question_type": "multiple_choice",
        "options": [
          {"value": "tie_dye", "label": "🎨 扎染手工艺体验"},
          {"value": "traditional_music", "label": "🎵 白族音乐舞蹈"},
          {"value": "architecture", "label": "🏛️ 古建筑文化探索"},
          {"value": "festivals", "label": "🎉 传统节庆活动"},
          {"value": "local_life", "label": "🏡 深入当地人生活"},
          {"value": "custom", "label": "✏️ 其他文化体验"}
        ],
        "allow_custom": true,
        "required": false,
        "reason": "基于用户提到的'白族文化体验'需求生成"
      },
      {
        "question_id": "q4",
        "question_text": "📸 您想拍好看照片，最希望在哪些场景留影？",
        "question_type": "multiple_choice",
        "options": [
          {"value": "erhai_sunrise", "label": "🌅 洱海日出日落"},
          {"value": "ancient_town", "label": "🏮 古城古镇风情"},
          {"value": "cangshan_scenery", "label": "🏔️ 苍山自然风光"},
          {"value": "couple_romantic", "label": "💑 情侣浪漫场景"},
          {"value": "cultural_sites", "label": "🎭 文化景点打卡"},
          {"value": "custom", "label": "✏️ 其他拍照需求"}
        ],
        "allow_custom": true,
        "required": true,
        "reason": "基于用户提到的'拍好看照片'需求生成"
      },
      {
        "question_id": "q5",
        "question_text": "⏰ 您希望轻松节奏，每天的活动强度偏好？",
        "question_type": "single_choice",
        "options": [
          {"value": "very_relaxed", "label": "🛋️ 非常轻松（每天1-2个景点）"},
          {"value": "moderate", "label": "🚶‍♀️ 适中节奏（每天2-3个景点）"},
          {"value": "flexible", "label": "🔄 灵活安排（根据心情调整）"}
        ],
        "required": true,
        "reason": "基于用户提到的'节奏不要太紧张'需求生成"
      },
      {
        "question_id": "q6",
        "question_text": "🚗 大理景点较分散，您偏好的交通方式？",
        "question_type": "multiple_choice", 
        "options": [
          {"value": "rental_car", "label": "🚙 租车自驾游"},
          {"value": "ebike_cycling", "label": "🚴‍♀️ 电动车环海骑行"},
          {"value": "taxi_didi", "label": "🚕 打车/网约车"},
          {"value": "local_tour", "label": "🚐 当地一日游团"},
          {"value": "mix_transport", "label": "🔄 多种方式结合"}
        ],
        "required": true,
        "reason": "基于大理旅游特点和用户轻松节奏偏好生成"
      }
    ],
    "estimated_completion_time": "5-8分钟",
    "ai_analysis": "基于您的描述，我提取了您的核心需求：情侣大理7天游、预算7-8千、文化体验+摄影+轻松节奏。我为您准备了6个针对性问题，这些问题将帮助我为您量身定制最适合的大理浪漫文化之旅。",
    "question_generation_logic": "问题基于用户输入的关键词动态生成：'特色民宿'→住宿风格细化、'地道美食'→大理特色美食、'白族文化'→文化体验方式、'拍照'→摄影场景偏好、'轻松节奏'→活动强度、目的地特点→交通方式"
  }
}
```

### 2. 📝 需求总结预览接口
**接口路径**: `POST /api/v1/travel/summarize-requirements`

#### 功能描述
用户提交初始需求和问题答案后，AI对所有信息进行智能分析和总结，生成**可编辑的需求描述预览**。此接口采用预览模式，用户可以修改AI生成的描述，修改后的内容将作为第三个接口的主要输入源。

#### 🔄 **核心变化**
- **预览模式**: 生成可编辑的描述，不最终保存到数据库
- **用户可修改**: 前端可以让用户编辑AI生成的需求描述
- **数据流优化**: 用户修改后的描述将成为第三个接口的核心输入

#### 请求参数
```json
{
  "session_id": "travel_session_20240301_001",
  "enable_thinking": false,
  "question_answers": [
    {
      "question_id": "q1",
      "answer": "traditional_bai",
      "custom_input": ""
    },
    {
      "question_id": "q2", 
      "answer": ["bai_cuisine", "street_snacks", "tea_culture"],
      "custom_input": "特别想尝试乳扇和三道茶"
    },
    {
      "question_id": "q3",
      "answer": ["tie_dye", "architecture", "local_life"],
      "custom_input": "希望能住在当地人家里体验一晚"
    },
    {
      "question_id": "q4",
      "answer": ["erhai_sunrise", "couple_romantic", "ancient_town"],
      "custom_input": ""
    },
    {
      "question_id": "q5",
      "answer": "very_relaxed",
      "custom_input": ""
    },
    {
      "question_id": "q6",
      "answer": ["rental_car", "ebike_cycling"],
      "custom_input": ""
    }
  ]
}
```

#### 响应示例
```json
{
  "code": 200,
  "msg": "success", 
  "data": {
    "session_id": "travel_session_20240301_001",
    "is_preview": true,
    "summary_description": "本次旅行为一次为期7天、从5月1日出发的双人情侣大理之行。核心旅行目标是深度体验白族文化，特别是对传统建筑、扎染手工艺和当地生活有浓厚兴趣，并希望住在当地人家里体验一晚。除了文化探索，旅行者也期望品尝地道美食如乳扇和三道茶，欣赏洱海日出等自然风光，并愿意参与轻松的摄影活动。整个旅程追求非常轻松的节奏，每天安排1-2个景点，拒绝紧张行程。预算范围为7000-8000元，体现了对住宿、交通和活动品质的合理要求。在交通方式上，倾向于租车自驾和电动车骑行的组合。总而言之，这是一次以白族文化深度体验为核心，融合了自然风光、美食体验和浪漫元素的品质之旅。",
    "thinking_process": {
      "analysis_steps": [
        {
          "step": "user_profile_analysis",
          "thought": "👥 分析用户画像和旅行偏好...",
          "details": "用户是情侣关系，选择传统白族民宿说明对文化体验有深度需求，自定义输入'住在当地人家里'体现了对authentic体验的渴望。预算7-8千属于中等消费水平，可以安排品质较好的体验项目。",
          "user_insights": ["文化体验导向", "注重authentic感受", "预算合理", "情侣浪漫需求"]
        },
        {
          "step": "preference_consolidation",
          "thought": "🎯 整合用户偏好，识别核心需求...",
          "details": "住宿：传统白族建筑+当地人家体验；美食：白族菜+街头小吃+茶文化，特别关注乳扇和三道茶；活动：扎染手工艺+建筑文化+深入当地生活；摄影：日出+浪漫场景+古镇风情；节奏：非常轻松；交通：自驾+骑行组合。",
          "preference_matrix": {
            "cultural_depth": "高",
            "comfort_level": "中上",
            "activity_intensity": "低",
            "authenticity_demand": "高",
            "romantic_elements": "中"
          }
        },
        {
          "step": "itinerary_framework",
          "thought": "📋 构建行程框架，平衡各项需求...",
          "details": "基于'非常轻松'的节奏要求，每天安排1-2个主要活动。文化体验分布在不同天数，确保深度而不匆忙。摄影需求与景点安排结合，浪漫元素融入日常活动中。",
          "framework_principles": ["慢节奏深体验", "文化主线贯穿", "浪漫元素点缀", "authentic体验优先"]
        }
      ],
      "reasoning_summary": "用户展现出对大理白族文化的深度兴趣和对authentic体验的强烈需求。结合情侣关系和轻松节奏偏好，最适合的是深度文化沉浸式旅行，重点在于质量而非数量的体验方式。"
    },
    "requirements_summary": {
      "travel_profile": {
        "type": "🌸 浪漫文化之旅",
        "style": "深度体验 + 休闲度假",
        "pace": "中等节奏，张弛有度"
      },
      "accommodation": {
        "type": "传统白族建筑风格民宿",
        "preference": "偏好传统白族建筑风格的民宿，希望深度体验当地文化氛围",
        "special_request": "希望能安排一晚住在当地人家里的民宿体验"
      },
      "dining": {
        "focus": ["白族传统菜肴", "古城街头小吃", "大理茶文化"],
        "must_try": ["乳扇", "三道茶"],
        "description": "重点体验白族传统美食文化，对乳扇和三道茶有特别兴趣"
      },
      "activities": {
        "cultural": ["扎染手工艺体验", "古建筑文化探索", "深入当地人生活"],
        "photography": ["洱海日出", "情侣浪漫场景", "古城古镇风情"],
        "leisure": ["非常轻松的节奏", "每天1-2个景点"]
      },
      "transportation": {
        "primary": "租车自驾",
        "secondary": "电动车环海骑行",
        "description": "租车解决长距离交通，重点体验洱海骑行的浪漫"
      },
      "schedule_preference": {
        "pace": "非常轻松",
        "daily_activities": "每天1-2个景点",
        "rest_time": "充足的休息和自由时间"
      },
      "budget_allocation": {
        "total": "7000-8000元（预估）",
        "accommodation": "30%",
        "dining": "25%", 
        "activities": "25%",
        "transportation": "15%",
        "shopping": "5%"
      }
    },
    "ai_insights": "根据您的详细回答，我为您规划了一次深度的白族文化沉浸之旅。您对传统建筑、手工艺体验和当地生活的兴趣，结合轻松的节奏偏好，非常适合慢节奏的文化探索。特别安排的民宿体验和乳扇、三道茶品尝将让您深入感受大理的文化精髓。",
    "next_step": "您可以修改上述需求描述，修改后点击'开始研究'按钮生成详细的旅行计划方案"
  }
}
```

### 3. 🎨 开始规划接口（流式响应）
**接口路径**: `POST /api/v1/travel/start-planning`

#### 功能描述
基于用户最终确认的需求描述，AI开始生成详细的旅行计划，支持流式返回AI的思考过程和最终的完整方案。此接口接收用户在第二个接口中可能修改过的最终描述作为核心输入。

#### 🔄 **核心变化**
- **最终描述输入**: 接收用户最终确认的需求描述（可能是修改后的）
- **数据流完整**: 确保用户修改的内容真正影响计划生成
- **状态管理**: 更新数据库状态为 `confirmed` → `planning` → `completed`

#### 请求参数
```json
{
  "session_id": "travel_session_20240301_001",
  "final_description": "本次旅行为一次为期7天、从5月1日出发的双人情侣大理之行。核心旅行目标是深度体验白族文化，特别是对传统建筑、扎染手工艺和当地生活有浓厚兴趣，并希望住在当地人家里体验一晚...",
  "enable_streaming": true,
  "enable_thinking": true,
  "planning_depth": "detailed",
  "include_alternatives": true
}
```

#### 流式响应格式
```json
// 流式数据块1 - 思考过程开始
{
  "type": "thinking_start",
  "data": {
    "message": "🤔 开始分析您的旅行需求，准备制定个性化方案...",
    "session_id": "travel_session_20240301_001",
    "user_profile": "情侣·文化体验·轻松节奏",
    "timestamp": "2024-03-01T10:00:00Z"
  }
}

// 流式数据块2 - 深度思考过程
{
  "type": "thinking_process", 
  "data": {
    "step": "requirement_analysis",
    "message": "🔍 深度分析您的需求特点...",
    "details": "您提到希望'住在当地人家里体验一晚'，这表明您对authentic的文化体验有强烈需求。结合'传统白族建筑'的选择和对'乳扇、三道茶'的特别兴趣，我判断您更适合深度文化沉浸式的旅行方式，而非走马观花式的观光。",
    "insights": [
      "authentic体验需求强烈",
      "对白族文化有深度兴趣", 
      "注重体验质量胜过数量",
      "情侣出行需要浪漫元素"
    ],
    "confidence": 0.92,
    "timestamp": "2024-03-01T10:00:15Z"
  }
}

// 流式数据块3 - 资源匹配思考
{
  "type": "thinking_process",
  "data": {
    "step": "resource_matching", 
    "message": "🗺️ 匹配大理旅游资源与您的需求...",
    "details": "基于您的需求，我正在筛选：1)传统白族民宿资源(优先喜洲、周城等文化村落)；2)authentic美食体验点(当地人推荐的小店而非游客餐厅)；3)手工艺体验工坊(扎染、木雕等)；4)适合情侣的浪漫拍照地点。",
    "matching_strategy": {
      "accommodation": "优先文化村落的传统民宿",
      "dining": "当地人推荐的authentic餐厅",
      "activities": "深度文化体验项目",
      "photography": "自然风光+人文场景结合"
    },
    "data_sources": ["携程民宿", "马蜂窝攻略", "当地向导推荐", "小红书网红点"],
    "timestamp": "2024-03-01T10:00:30Z"
  }
}

// 流式数据块4 - 行程构建思考
{
  "type": "thinking_process",
  "data": {
    "step": "itinerary_construction",
    "message": "📋 构建符合您节奏的7天行程框架...",
    "details": "考虑到您希望'节奏不要太紧张'且选择'非常轻松'的活动强度，我将每天安排1-2个主要活动，留出充足的自由时间和休息空间。文化体验将分散在不同天数，避免疲劳，同时确保每个体验都有足够的时间深入了解。",
    "design_principles": [
      "每天1-2个核心活动",
      "文化体验循序渐进",
      "预留充足自由时间",
      "浪漫时刻自然融入",
      "摄影机会贯穿全程"
    ],
    "time_allocation": {
      "cultural_activities": "40%",
      "leisure_time": "35%", 
      "romantic_moments": "15%",
      "transportation": "10%"
    },
    "timestamp": "2024-03-01T10:00:45Z"
  }
}

// 流式数据块5 - 方案优化思考
{
  "type": "thinking_process",
  "data": {
    "step": "plan_optimization",
    "message": "⚡ 优化方案，确保体验质量...",
    "details": "基于您的预算7-8千元，我正在优化性价比：住宿选择传统民宿而非高端酒店，重点投入在文化体验和特色美食上。同时考虑5月大理的天气特点，安排室内外活动的合理搭配。",
    "optimization_factors": [
      "预算合理分配",
      "季节天气适应",
      "体验深度最大化",
      "时间效率优化",
      "backup方案准备"
    ],
    "budget_strategy": "住宿30% + 体验35% + 美食25% + 交通10%",
    "timestamp": "2024-03-01T10:01:00Z"
  }
}

// 流式数据块6 - 完整计划
{
  "type": "plan_complete",
  "data": {
    "session_id": "travel_session_20240301_001",
    "thinking_summary": {
      "total_thinking_time": "1分15秒",
      "analysis_depth": "深度分析",
      "key_insights": [
        "用户偏好authentic文化体验",
        "轻松节奏但要求体验质量",
        "情侣关系需要浪漫元素融入",
        "预算适中，注重性价比"
      ],
      "decision_rationale": "基于深度需求分析，制定了以文化沉浸为主线、浪漫体验为点缀、轻松节奏为基调的7天行程，确保每个体验都有足够的时间深入感受。"
    },
    "plan_title": "🌸 大理浪漫文化之旅 · 7天6晚深度体验",
    "plan_summary": {
      "theme": "文化体验 + 浪漫度假",
      "highlights": ["洱海日出", "白族文化", "古城夜景", "苍山索道", "扎染体验"],
      "total_cost": "约7500元/2人"
    },
    "detailed_itinerary": {
      "day1": {
        "date": "2024-05-01",
        "title": "🛬 初到大理 · 古城初印象",
        "theme": "抵达适应日",
        "activities": [
          {
            "time": "14:00-15:30",
            "activity": "✈️ 抵达大理机场",
            "description": "从北京出发，抵达大理荒草坝机场",
            "transport": "🚗 机场大巴或租车前往古城（约40分钟）",
            "cost": "机场大巴25元/人，租车约150元/天"
          },
          {
            "time": "16:00-17:00", 
            "activity": "🏨 入住精品民宿",
            "description": "推荐：【云渡洱海精品客栈】- 古城内，白族建筑风格，可观洱海",
            "location": "大理古城人民路",
            "cost": "约350元/晚",
            "booking_tip": "💡 建议提前在携程预订，评分4.8分以上"
          },
          {
            "time": "17:30-19:30",
            "activity": "🚶‍♀️ 大理古城漫步",
            "description": "沿人民路、洋人街感受古城氛围，参观五华楼、大理文庙",
            "highlights": ["🏮 古城夜景", "🎭 街头艺人表演", "🛍️ 特色小店"],
            "cost": "免费"
          },
          {
            "time": "19:30-21:00",
            "activity": "🍽️ 品尝大理特色晚餐",
            "description": "推荐餐厅：【再回首凉鸡米线】+ 【杨记乳扇】",
            "must_try": ["过桥米线", "乳扇", "雕梅", "三道茶"],
            "cost": "约100元/2人",
            "location": "古城内复兴路"
          }
        ],
        "accommodation": "云渡洱海精品客栈",
        "daily_cost": "约625元",
        "weather_tip": "🌤️ 大理5月气温18-25°C，建议携带薄外套",
        "cultural_note": "💫 大理古城有1300多年历史，是白族文化的重要载体"
      },
      "day2": {
        "date": "2024-05-02",
        "title": "🌅 洱海日出 · 环海东路骑行",
        "theme": "自然风光日",
        "activities": [
          {
            "time": "06:00-07:30",
            "activity": "🌅 洱海日出观赏",
            "description": "前往洱海东岸观日出，推荐地点：小普陀或海东镇",
            "transport": "🚗 租车前往（约30分钟）",
            "photography_tips": ["📸 最佳拍摄时间6:30-7:00", "🎨 建议携带三脚架", "💑 情侣剪影照绝佳机会"],
            "cost": "油费约30元"
          },
          {
            "time": "08:00-09:00",
            "activity": "🥐 海边早餐",
            "description": "在洱海边享用早餐，推荐【海景咖啡厅】",
            "specialties": ["云南小粒咖啡", "鲜花饼", "洱海鱼早餐"],
            "cost": "约80元/2人"
          },
          {
            "time": "09:30-16:00",
            "activity": "🚴‍♀️ 环海东路骑行",
            "description": "租用电动车沿环海东路骑行，途经双廊、挖色等景点",
            "route": "海东镇 → 双廊古镇 → 南诏风情岛 → 挖色镇",
            "highlights": ["🏝️ 南诏风情岛", "📷 双廊网红拍照点", "🎨 白族民居建筑"],
            "cost": "电动车租赁80元/天，景点门票约100元/人"
          },
          {
            "time": "16:30-18:00",
            "activity": "🎨 双廊古镇探索",
            "description": "参观杨丽萍艺术酒店、赵青故居，体验白族文化",
            "cultural_experience": ["白族三道茶", "民族服装拍照", "手工艺品制作"],
            "cost": "约150元/2人"
          },
          {
            "time": "18:30-20:00",
            "activity": "🍽️ 洱海边晚餐",
            "description": "品尝洱海鱼宴，推荐【洱海渔家】",
            "signature_dishes": ["洱海鱼火锅", "酸辣鱼", "白族八大碗"],
            "cost": "约200元/2人"
          }
        ],
        "accommodation": "云渡洱海精品客栈",
        "daily_cost": "约640元",
        "travel_tip": "🚴‍♀️ 环海骑行全程约120公里，建议选择重点路段体验",
        "photo_spots": ["双廊南诏风情岛", "洱海U形弯道", "白族民居前"]
      },
      "day3": {
        "date": "2024-05-03", 
        "title": "🏔️ 苍山探险 · 索道云海",
        "theme": "山岳体验日",
        "activities": [
          {
            "time": "08:30-09:30",
            "activity": "🚗 前往苍山索道",
            "description": "驾车前往苍山洗马潭索道站",
            "transport": "古城到索道站约20分钟车程",
            "cost": "停车费20元"
          },
          {
            "time": "09:30-12:00",
            "activity": "🚠 苍山索道体验",
            "description": "乘坐洗马潭索道上山，观赏苍山十九峰全景",
            "route": "苍山门 → 七龙女池 → 洗马潭",
            "highlights": ["☁️ 云海奇观", "🌲 原始森林", "🏞️ 高山湖泊"],
            "cost": "往返索道票280元/人，苍山门票40元/人"
          },
          {
            "time": "12:00-13:30",
            "activity": "🍽️ 山顶餐厅用餐",
            "description": "在洗马潭餐厅享用午餐，品尝高山特色菜",
            "specialties": ["松茸炖鸡", "野菜汤", "苍山雪梨"],
            "cost": "约120元/2人"
          },
          {
            "time": "14:00-16:00",
            "activity": "🥾 洗马潭徒步",
            "description": "环洗马潭徒步，欣赏高山湖泊美景",
            "difficulty": "轻松级别，适合情侣出行",
            "photo_opportunities": ["💑 湖边合影", "🏔️ 苍山全景", "🌸 高山杜鹃（5月盛开）"],
            "cost": "免费"
          },
          {
            "time": "16:30-17:30",
            "activity": "🚠 下山返回",
            "description": "乘索道下山，沿途欣赏大理坝子全景",
            "sunset_viewing": "🌅 如天气晴好，可观赏苍山夕阳",
            "cost": "已含在往返票内"
          },
          {
            "time": "18:30-20:00",
            "activity": "🍽️ 古城内晚餐",
            "description": "回到古城，在【大理人家】品尝白族风味",
            "recommended_dishes": ["白族酸辣鱼", "喜洲粑粑", "乳扇卷"],
            "cost": "约150元/2人"
          }
        ],
        "accommodation": "云渡洱海精品客栈",
        "daily_cost": "约890元",
        "altitude_note": "⛰️ 洗马潭海拔3920米，注意防寒和防晒",
        "weather_dependent": "☁️ 建议选择晴朗天气上山，云海景观更佳"
      },
      "day4": {
        "date": "2024-05-04",
        "title": "🎨 喜洲古镇 · 白族文化深度体验",
        "theme": "文化沉浸日",
        "activities": [
          {
            "time": "09:00-10:00",
            "activity": "🚗 前往喜洲古镇",
            "description": "驾车前往喜洲，途经洱海西岸风光",
            "scenic_route": "大理古城 → 环海西路 → 喜洲古镇",
            "distance": "约18公里，40分钟车程",
            "cost": "油费约25元"
          },
          {
            "time": "10:00-12:00",
            "activity": "🏛️ 喜洲古镇游览",
            "description": "参观严家大院、侯家大院等白族传统建筑",
            "cultural_sites": [
              "严家大院 - 白族建筑典范",
              "侯家大院 - 民国时期商人宅邸", 
              "喜洲老街 - 传统商业街区"
            ],
            "cost": "门票60元/人，导览服务50元"
          },
          {
            "time": "12:00-13:30",
            "activity": "🥧 品尝喜洲粑粑",
            "description": "在【破酥粑粑店】品尝正宗喜洲粑粑",
            "varieties": ["甜味（玫瑰糖）", "咸味（韭菜鸡蛋）", "传统白糖粑粑"],
            "cultural_story": "💫 喜洲粑粑有300多年历史，是白族传统小食",
            "cost": "约40元/2人"
          },
          {
            "time": "14:00-16:30",
            "activity": "🎨 白族扎染体验课程",
            "description": "参加【周城扎染工坊】的手工扎染体验",
            "experience_content": [
              "🧵 学习传统扎染技法",
              "🎨 亲手制作扎染作品",
              "📚 了解白族扎染历史文化",
              "🎁 带走自制扎染纪念品"
            ],
            "duration": "2.5小时深度体验",
            "cost": "180元/人（含材料和作品）"
          },
          {
            "time": "17:00-18:30",
            "activity": "🌾 海舌生态公园漫步",
            "description": "前往海舌公园，在洱海边的生态湿地漫步",
            "romantic_activities": [
              "💑 洱海边情侣照",
              "🌅 欣赏洱海夕阳", 
              "🦆 观赏水鸟生态",
              "🌸 花海中漫步"
            ],
            "cost": "免费，停车费10元"
          },
          {
            "time": "19:00-20:30",
            "activity": "🍽️ 白族家宴体验",
            "description": "在【白族人家】享用传统家宴",
            "authentic_dishes": [
              "白族八大碗",
              "生皮（白族特色）",
              "雕梅扣肉",
              "白族三道茶仪式"
            ],
            "cultural_performance": "🎭 白族歌舞表演",
            "cost": "约250元/2人"
          }
        ],
        "accommodation": "云渡洱海精品客栈",
        "daily_cost": "约605元",
        "cultural_highlight": "🎨 这一天将深度体验白族文化，从建筑到手工艺，从美食到艺术",
        "souvenir_recommendation": "扎染作品、白族银饰、喜洲粑粑"
      },
      "day5": {
        "date": "2024-05-05",
        "title": "🍃 茶马古道 · 沙溪古镇探秘",
        "theme": "历史文化探索日",
        "activities": [
          {
            "time": "08:00-10:30",
            "activity": "🚗 前往沙溪古镇",
            "description": "驾车前往剑川沙溪古镇，体验茶马古道文化",
            "route": "大理 → 剑川 → 沙溪古镇",
            "distance": "约130公里，2.5小时车程",
            "scenic_stops": ["剑湖观景台", "白族村落"],
            "cost": "油费约100元，高速费约60元"
          },
          {
            "time": "11:00-12:30",
            "activity": "🏛️ 沙溪古镇游览",
            "description": "探索被称为'茶马古道上唯一幸存的古集市'的沙溪",
            "historical_sites": [
              "寺登四方街 - 古代集市中心",
              "兴教寺 - 明代佛教建筑",
              "古戏台 - 白族传统戏曲表演地",
              "古槐树 - 千年古树见证历史"
            ],
            "cost": "古镇门票免费，兴教寺20元/人"
          },
          {
            "time": "12:30-14:00",
            "activity": "🍽️ 古镇特色午餐",
            "description": "在【老马店】品尝马帮菜",
            "historical_dishes": [
              "马帮肉",
              "沙溪豆腐",
              "剑川白族土八碗",
              "酥油茶"
            ],
            "cultural_story": "🐎 体验当年马帮商队的饮食文化",
            "cost": "约120元/2人"
          },
          {
            "time": "14:30-16:30",
            "activity": "🎭 白族木雕体验",
            "description": "参观剑川木雕工艺坊，学习传统木雕技艺",
            "experience_content": [
              "🔨 学习基础木雕技法",
              "🎨 制作简单木雕作品",
              "📖 了解剑川木雕历史",
              "🏪 参观大师工作室"
            ],
            "master_introduction": "师从国家级非遗传承人",
            "cost": "体验费150元/人"
          },
          {
            "time": "17:00-18:00",
            "activity": "🌄 黑潓江畔漫步",
            "description": "沿黑潓江散步，欣赏古镇田园风光",
            "romantic_moments": [
              "🌾 田园风光摄影",
              "🦆 江边水鸟观赏",
              "🌅 夕阳西下美景",
              "💑 古桥上的浪漫时光"
            ],
            "cost": "免费"
          },
          {
            "time": "18:30-20:00",
            "activity": "🍽️ 返程途中晚餐",
            "description": "在剑川县城品尝当地特色菜",
            "recommended_restaurant": "【剑川人家】",
            "specialties": ["剑川火腿", "松茸炖鸡", "野菜汤"],
            "cost": "约100元/2人"
          },
          {
            "time": "20:00-22:30",
            "activity": "🚗 返回大理古城",
            "description": "夜间驾车返回大理，欣赏沿途夜景",
            "safety_note": "🚗 注意夜间行车安全，建议两人轮流驾驶",
            "cost": "油费约100元"
          }
        ],
        "accommodation": "云渡洱海精品客栈",
        "daily_cost": "约750元",
        "cultural_significance": "🏛️ 沙溪是茶马古道文化的重要遗存，UNESCO推荐的文化遗产地",
        "photography_tips": "📸 古镇建筑、田园风光、手工艺制作过程都是绝佳拍摄题材"
      },
      "day6": {
        "date": "2024-05-06",
        "title": "🌺 蝴蝶泉 · 三塔倒影公园",
        "theme": "经典景点完美收官",
        "activities": [
          {
            "time": "09:00-10:00",
            "activity": "🚗 前往蝴蝶泉",
            "description": "驾车前往著名的蝴蝶泉景区",
            "cultural_background": "💫 五朵金花电影拍摄地，白族爱情传说圣地",
            "distance": "古城到蝴蝶泉约25公里，40分钟车程",
            "cost": "油费约30元，停车费15元"
          },
          {
            "time": "10:00-12:00",
            "activity": "🦋 蝴蝶泉游览",
            "description": "参观蝴蝶泉，了解白族爱情传说",
            "romantic_activities": [
              "💑 在许愿树下许愿",
              "🦋 蝴蝶博物馆参观",
              "📷 经典景点打卡拍照",
              "🌸 花园中漫步"
            ],
            "legend_story": "🌟 霞郎和雯姑的爱情传说",
            "cost": "门票60元/人"
          },
          {
            "time": "12:30-14:00",
            "activity": "🍽️ 景区内午餐",
            "description": "在蝴蝶泉餐厅享用午餐",
            "recommended_dishes": ["白族风味套餐", "洱海鱼", "野生菌汤"],
            "cost": "约100元/2人"
          },
          {
            "time": "14:30-17:00",
            "activity": "🗼 崇圣寺三塔文化旅游区",
            "description": "参观大理标志性景点 - 崇圣寺三塔",
            "historical_significance": "🏛️ 南诏国和大理国时期的皇家寺院",
            "main_attractions": [
              "三塔倒影公园 - 经典拍照点",
              "崇圣寺大雄宝殿 - 重建的古代建筑群",
              "望海楼 - 俯瞰洱海全景",
              "雨铜观音殿 - 南诏国文物"
            ],
            "cost": "门票121元/人"
          },
          {
            "time": "17:30-19:00",
            "activity": "📸 三塔倒影拍摄",
            "description": "在三塔倒影公园拍摄经典倒影照片",
            "photography_guide": [
              "🌅 最佳拍摄时间：下午5-6点",
              "📱 推荐拍摄角度：正面倒影、侧面剪影",
              "💑 情侣合影：以三塔为背景",
              "🎨 构图建议：利用水面倒影增强画面效果"
            ],
            "cost": "免费"
          },
          {
            "time": "19:30-21:00",
            "activity": "🍽️ 告别晚餐",
            "description": "在【大理印象】享用丰盛的告别晚餐",
            "farewell_feast": [
              "大理全鱼宴",
              "白族八大碗",
              "特色烤乳扇",
              "三道茶仪式"
            ],
            "atmosphere": "🎭 配有白族歌舞表演",
            "cost": "约300元/2人"
          },
          {
            "time": "21:30-22:30",
            "activity": "🌙 古城夜游",
            "description": "最后一晚的古城漫步，回味美好时光",
            "romantic_spots": [
              "🏮 五华楼夜景",
              "🎶 洋人街酒吧街",
              "🛍️ 购买纪念品",
              "☕ 咖啡厅小憩"
            ],
            "souvenir_shopping": "扎染制品、银饰、普洱茶、鲜花饼",
            "cost": "约200元"
          }
        ],
        "accommodation": "云渡洱海精品客栈",
        "daily_cost": "约1026元",
        "perfect_ending": "🌟 用经典景点为这次浪漫之旅画上完美句号",
        "memory_making": "📱 建议制作旅行相册，记录美好回忆"
      },
      "day7": {
        "date": "2024-05-07",
        "title": "🛫 温馨告别 · 返程回京",
        "theme": "轻松返程日",
        "activities": [
          {
            "time": "09:00-10:00",
            "activity": "🧳 收拾行李 & 退房",
            "description": "整理行李，与民宿主人告别",
            "packing_tips": [
              "🎁 纪念品包装保护",
              "📱 充电器等物品检查",
              "🧴 液体物品托运准备",
              "📋 退房手续办理"
            ],
            "cost": "无"
          },
          {
            "time": "10:30-11:30",
            "activity": "☕ 最后的大理时光",
            "description": "在古城内享用悠闲早餐，品味最后的大理时光",
            "recommended_cafe": "【既下山】咖啡店",
            "farewell_breakfast": ["云南小粒咖啡", "鲜花饼", "酸奶"],
            "atmosphere": "🌸 在花香中品味离别的不舍",
            "cost": "约60元/2人"
          },
          {
            "time": "12:00-13:00",
            "activity": "🛍️ 最后采购",
            "description": "购买特产和纪念品",
            "must_buy_list": [
              "🌹 鲜花饼（嘉华品牌推荐）",
              "🍃 普洱茶（生茶或熟茶）",
              "🎨 扎染制品",
              "💍 白族银饰",
              "🥜 核桃、松子等坚果"
            ],
            "shopping_locations": "古城内特产店、机场免税店",
            "cost": "约400元"
          },
          {
            "time": "13:30-14:30",
            "activity": "🚗 前往机场",
            "description": "驾车前往大理荒草坝机场",
            "route_planning": "古城 → 机场高速 → 大理机场",
            "time_buffer": "预留充足时间，避免误机",
            "car_return": "🚗 在机场还车（如选择租车）",
            "cost": "油费约40元，还车费用已含"
          },
          {
            "time": "15:00-16:00",
            "activity": "✈️ 机场办理手续",
            "description": "办理值机、安检等手续",
            "airport_services": [
              "🧳 行李托运",
              "📱 值机选座",
              "🛂 安检通过",
              "🛍️ 免税店最后购物"
            ],
            "flight_preparation": "确认航班信息，准备登机",
            "cost": "机场建设费已含在机票内"
          },
          {
            "time": "16:30-19:30",
            "activity": "✈️ 返程航班",
            "description": "大理飞往北京",
            "flight_time": "约3小时",
            "in_flight_activities": [
              "📸 整理照片",
              "📝 写旅行日记",
              "💭 回味美好时光",
              "📱 分享朋友圈"
            ],
            "arrival": "🏠 温暖的家在等待"
          }
        ],
        "daily_cost": "约500元（不含机票）",
        "perfect_memory": "🌟 带着满满的回忆和美好的体验回到温暖的家",
        "follow_up": "📱 建议制作旅行视频，与朋友分享这次难忘的大理之旅"
      }
    },
    "cost_breakdown": {
      "total_estimated": "约7500元/2人（不含往返机票）",
      "daily_average": "约1071元/天",
      "category_breakdown": {
        "accommodation": {
          "amount": "2100元（6晚 × 350元/晚）",
          "percentage": "28%"
        },
        "dining": {
          "amount": "1870元",
          "percentage": "25%"
        },
        "activities_tickets": {
          "amount": "1680元",
          "percentage": "22%"
        },
        "transportation": {
          "amount": "1050元（含租车、油费）",
          "percentage": "14%"
        },
        "shopping_souvenirs": {
          "amount": "800元",
          "percentage": "11%"
        }
      }
    },
    "travel_tips": {
      "packing_essentials": [
        "🧴 防晒霜（高原紫外线强）",
        "🧥 薄外套（早晚温差大）",
        "👟 舒适步行鞋",
        "📷 相机/充电宝",
        "💊 常用药品",
        "🆔 身份证件"
      ],
      "weather_guide": {
        "may_climate": "气温18-25°C，多晴天",
        "clothing_suggestion": "春秋装为主，备薄外套",
        "uv_protection": "☀️ 高原地区紫外线强，注意防晒"
      },
      "cultural_etiquette": [
        "🙏 尊重白族文化和宗教信仰",
        "📸 拍照前询问当地人意见",
        "🎁 适当购买当地特产支持当地经济",
        "🌱 保护环境，不乱扔垃圾"
      ],
      "health_safety": [
        "💧 多喝水，预防高原反应",
        "🍽️ 注意饮食卫生",
        "🚗 自驾注意山路安全",
        "📱 保持通讯畅通"
      ]
    },
    "alternative_options": {
      "budget_conscious": {
        "title": "🎒 经济版方案",
        "changes": [
          "选择青年旅社或经济型酒店（200元/晚）",
          "减少高消费活动，增加免费景点",
          "选择当地小餐馆就餐"
        ],
        "total_cost": "约5500元/2人"
      },
      "luxury_upgrade": {
        "title": "👑 豪华版方案", 
        "changes": [
          "升级五星级度假酒店（800元/晚）",
          "增加私人导游服务",
          "体验高端SPA和养生项目"
        ],
        "total_cost": "约12000元/2人"
      },
      "weather_backup": {
        "title": "🌧️ 雨天备选方案",
        "indoor_activities": [
          "大理州博物馆参观",
          "白族文化体验馆",
          "茶艺课程学习",
          "古城内深度文化游"
        ]
      }
    },
    "booking_information": {
      "recommended_platforms": {
        "accommodation": ["携程", "去哪儿", "Airbnb"],
        "transportation": ["携程", "去哪儿", "飞猪"],
        "activities": ["马蜂窝", "携程当地玩乐", "美团"]
      },
      "booking_timeline": "建议提前15-30天预订，获得更好价格和选择",
      "cancellation_policy": "选择支持免费取消的产品，增加行程灵活性"
    },
    "contact_information": {
      "emergency_contacts": [
        "大理旅游投诉电话：0872-2316748",
        "大理急救电话：120",
        "大理报警电话：110"
      ],
      "useful_apps": [
        "高德地图（导航）",
        "大众点评（美食）",
        "携程（预订）",
        "微信（支付）"
      ]
    },
    "ai_planning_notes": "🤖 本计划基于您的个人偏好和当前旅游资源状况生成，参考了携程、马蜂窝、去哪儿等主流平台的最新信息。建议根据实际情况灵活调整行程安排。",
    "generated_at": "2024-03-01T10:05:00Z",
    "planning_duration": "约5分钟"
  }
}
```

## 📊 技术实现架构

### 数据模型设计

#### 1. 旅行会话表 (TravelSession)
```go
type TravelSession struct {
    Model
    SessionID        string    `json:"session_id" gorm:"unique_index;not null"`
    UserID           *int      `json:"user_id" gorm:"index"`
    Status           string    `json:"status"`           // init/answered/confirmed/planning/completed
    UserInput        string    `json:"user_input" gorm:"type:text"`
    BasicRequirements string   `json:"basic_requirements" gorm:"type:text"`
    GeneratedQuestions string  `json:"generated_questions" gorm:"type:text"`
    UserAnswers      string    `json:"user_answers" gorm:"type:text"`
    RequirementsSummary string `json:"requirements_summary" gorm:"type:text"`
    FinalDescription string    `json:"final_description" gorm:"type:text"`    // 用户最终确认的描述
    TravelPlan       string    `json:"travel_plan" gorm:"type:longtext"`
    AIAnalysis       string    `json:"ai_analysis" gorm:"type:text"`
    CreatedAt        time.Time `json:"created_at"`
    UpdatedAt        time.Time `json:"updated_at"`
}
```

#### 2. 旅行问题模板表 (TravelQuestionTemplate)
```go
type TravelQuestionTemplate struct {
    Model
    QuestionType     string `json:"question_type"`    // accommodation/dining/activity/transport
    QuestionText     string `json:"question_text"`
    Options          JSON   `json:"options"`
    ApplicableRegions JSON  `json:"applicable_regions"`
    Priority         int    `json:"priority"`
    IsActive         bool   `json:"is_active"`
}
```

#### 3. 旅行计划缓存表 (TravelPlanCache)
```go
type TravelPlanCache struct {
    Model
    SessionID        string    `json:"session_id" gorm:"index"`
    PlanContent      TEXT      `json:"plan_content"`
    PlanHash         string    `json:"plan_hash" gorm:"index"`
    ExpiresAt        time.Time `json:"expires_at"`
}
```

### API接口设计

#### 路由配置
```go
// 在 routers/router.go 中添加
func InitRouter() *gin.Engine {
    // ... 现有代码 ...
    
    // AI旅行计划接口（不需要认证）
    r.POST("/api/v1/travel/init-requirements", v1.InitTravelRequirements)
    r.POST("/api/v1/travel/summarize-requirements", v1.SummarizeTravelRequirements)
    r.POST("/api/v1/travel/start-planning", v1.StartTravelPlanning)
    
    // 可选：需要认证的高级功能
    apiv1 := r.Group("/api/v1")
    apiv1.Use(jwt.JWT())
    {
        apiv1.GET("/travel/sessions", v1.GetTravelSessions)
        apiv1.GET("/travel/sessions/:id", v1.GetTravelSession)
        apiv1.DELETE("/travel/sessions/:id", v1.DeleteTravelSession)
    }
    
    return r
}
```

### Gemini AI集成增强

#### 流式响应支持
```go
// 在 pkg/gemini/gemini.go 中添加

// ThinkingCallback 思考过程回调函数类型
type ThinkingCallback func(step, message, details string, metadata map[string]interface{})

// StreamingCallback 流式响应回调函数类型  
type StreamingCallback func(chunk string, isThinking bool)

// GenerateContentWithThinking 支持思考过程的内容生成
func (c *Client) GenerateContentWithThinking(prompt string, enableThinking bool, callback ThinkingCallback) (string, error) {
    if c.client == nil {
        return "", fmt.Errorf("Gemini客户端未初始化")
    }

    ctx := context.Background()
    
    // 如果启用思考过程，使用思考模式
    if enableThinking {
        log.Printf("🧠 启用思考过程模式")
        
        // 构建带思考提示的prompt
        thinkingPrompt := fmt.Sprintf(`
请按照以下格式进行思考和回答：

<thinking>
在这里展示你的详细思考过程：
1. 分析用户需求的关键点
2. 考虑相关的背景信息和约束条件  
3. 评估不同的方案选择
4. 解释你的决策逻辑
</thinking>

<answer>
在这里给出最终的回答
</answer>

用户问题：%s`, prompt)

        // 配置生成参数，启用思考过程
        config := &genai.GenerateContentConfig{
            ThinkingConfig: &genai.ThinkingConfig{
                IncludeThoughts: true,
            },
        }

        contents := genai.Text(thinkingPrompt)
        resp, err := c.client.Models.GenerateContent(ctx, c.config.Model, contents, config)
        
        if err != nil {
            return "", err
        }

        // 解析思考过程和最终答案
        result := c.parseThinkingResponse(resp, callback)
        return result, nil
    }
    
    // 普通模式
    return c.GenerateContentSimple(prompt)
}

// GenerateTravelPlanStream 流式生成旅行计划
func (c *Client) GenerateTravelPlanStream(requirements string, enableThinking bool, callback StreamingCallback) error {
    // 实现流式响应逻辑
    // 支持实时返回AI思考过程和计划生成过程
    
    if enableThinking {
        // 模拟思考过程的流式返回
        thinkingSteps := []struct {
            step    string
            message string
            details string
        }{
            {"requirement_analysis", "🔍 分析用户需求特点", "正在深度解析用户的旅行偏好和约束条件..."},
            {"destination_research", "🗺️ 研究目的地资源", "正在匹配目的地特色与用户需求..."},
            {"itinerary_design", "📋 设计行程框架", "正在构建符合用户节奏的行程安排..."},
            {"optimization", "⚡ 优化方案细节", "正在优化成本效益和体验质量..."},
        }
        
        for _, step := range thinkingSteps {
            thinkingContent := fmt.Sprintf(`{"type":"thinking_process","data":{"step":"%s","message":"%s","details":"%s","timestamp":"%s"}}`, 
                step.step, step.message, step.details, time.Now().Format(time.RFC3339))
            callback(thinkingContent, true)
            time.Sleep(2 * time.Second) // 模拟思考时间
        }
    }
    
    // 生成最终计划
    plan, err := c.GenerateTravelPlan(requirements, enableThinking)
    if err != nil {
        return err
    }
    
    callback(plan, false)
    return nil
}

// parseThinkingResponse 解析包含思考过程的响应
func (c *Client) parseThinkingResponse(resp *genai.GenerateContentResponse, callback ThinkingCallback) string {
    // 解析<thinking>和<answer>标签
    // 调用callback返回思考过程
    // 返回最终答案
    
    var fullText string
    for _, part := range resp.Candidates[0].Content.Parts {
        if part.Text != "" {
            fullText += part.Text
        }
    }
    
    // 提取思考过程
    if strings.Contains(fullText, "<thinking>") && strings.Contains(fullText, "</thinking>") {
        thinkingStart := strings.Index(fullText, "<thinking>") + len("<thinking>")
        thinkingEnd := strings.Index(fullText, "</thinking>")
        thinkingContent := fullText[thinkingStart:thinkingEnd]
        
        if callback != nil {
            callback("detailed_thinking", "🧠 AI详细思考过程", thinkingContent, map[string]interface{}{
                "thinking_length": len(thinkingContent),
                "confidence": 0.9,
            })
        }
    }
    
    // 提取最终答案
    if strings.Contains(fullText, "<answer>") && strings.Contains(fullText, "</answer>") {
        answerStart := strings.Index(fullText, "<answer>") + len("<answer>")
        answerEnd := strings.Index(fullText, "</answer>")
        return strings.TrimSpace(fullText[answerStart:answerEnd])
    }
    
    return fullText
}

// GenerateTravelPlan 专门为旅行计划优化的生成函数
func (c *Client) GenerateTravelPlan(requirements string, enableThinking bool) (string, error) {
    // 包含中国旅游平台数据参考提示词
    prompt := fmt.Sprintf(`
你是中国顶级的旅行规划专家，请基于以下用户需求制定详细的旅行计划。

用户需求：%s

请参考中国主流旅游平台信息：
- 携程：住宿预订、景点门票、价格参考
- 马蜂窝：旅游攻略、用户评价、实用贴士  
- 大众点评：餐厅推荐、本地生活服务
- 小红书：网红景点、拍照攻略、穿搭建议
- 抖音/快手：热门景点、当地特色体验

制定计划时请确保：
1. 🏨 具体的住宿推荐（含预订平台和价格）
2. 🍽️ 详细的餐饮安排（含特色推荐）
3. 🎯 完整的景点行程（含门票和时间安排）
4. 🚗 清晰的交通规划（含具体路线）
5. 💰 透明的费用预算（含详细分解）
6. 📸 最佳拍照时间和地点推荐
7. 🎁 当地特产和购物建议
8. ⚠️ 实用的注意事项和应急信息

请用JSON格式返回完整的旅行计划。`, requirements)

    return c.GenerateContentWithThinking(prompt, enableThinking, nil)
}
```

#### 提示词模板系统
```go
type PromptTemplate struct {
    InitQuestions    string
    RequirementsSummary string
    TravelPlanning   string
    ChinaTourismData string
}

var TravelPromptTemplates = PromptTemplate{
    InitQuestions: `
你是一个专业的AI旅行规划师。用户刚刚输入了他们的旅行需求描述，请你：

1. 首先解析用户输入，提取关键信息：
用户输入：{{.UserInput}}

2. 然后基于提取的信息，生成5-8个个性化问题来深入了解用户偏好。

解析要求：
- 出发地和目的地
- 旅行时间和时长  
- 人数和关系
- 预算范围
- 兴趣偏好关键词
- 旅行节奏偏好

问题生成原则：
- 每个问题都要与用户提到的具体需求相关联
- 如果用户提到"特色民宿"，问题要细化民宿类型
- 如果用户提到"地道美食"，问题要针对当地特色
- 如果用户提到"文化体验"，问题要具体到文化活动类型
- 如果用户提到"拍照"，问题要针对摄影场景偏好
- 根据目的地特点调整交通和活动选项

每个问题需要包含：
- 问题ID
- 问题文本（带emoji，引用用户的具体需求）
- 问题类型（single_choice/multiple_choice/text_input）
- 预设选项列表（结合目的地特色）
- 是否允许自定义输入
- 是否必填
- 生成原因（基于用户哪个需求生成）

请用JSON格式返回，确保问题针对性强且实用。
    `,
    
    RequirementsSummary: `
作为专业旅行规划师，请分析用户的完整需求信息，生成结构化的需求总结。

用户原始输入：{{.UserInput}}
提取的基础信息：{{.ExtractedInfo}}
用户问题答案：{{.QuestionAnswers}}

请综合分析用户的原始表达和详细回答，总结：

1. 旅行类型和风格定位
2. 住宿偏好详细分析（结合用户的具体要求和自定义输入）
3. 餐饮需求和体验重点（特别关注用户提到的特色需求）
4. 活动兴趣和文化偏好（深入分析用户的文化体验期待）
5. 摄影和记录需求（如果用户提到拍照需求）
6. 交通出行方式选择
7. 时间安排和节奏偏好（结合用户表达的节奏要求）
8. 预算分配建议
9. 特殊需求处理（用户在自定义输入中的特别要求）
10. AI洞察和个性化建议

请用JSON格式返回，确保分析深入且个性化。
    `,
    
    TravelPlanning: `
你是中国顶级的旅行规划专家，精通全国各地的旅游资源。请基于用户需求制定详细的旅行计划。

用户需求总结：{{.RequirementsSummary}}

请参考以下中国主流旅游平台的信息来源：
- 携程网：酒店预订、景点门票、当地玩乐
- 马蜂窝：旅游攻略、用户评价、实用信息
- 去哪儿：价格对比、交通信息
- 大众点评：餐厅推荐、本地生活
- 小红书：网红景点、拍照攻略
- 抖音/快手：热门景点、当地特色

制定计划时请考虑：
1. 🏨 住宿：推荐具体酒店/民宿，包含预订平台和价格
2. 🍽️ 餐饮：推荐特色餐厅和必吃美食
3. 🎯 景点：详细行程安排，包含门票信息
4. 🚗 交通：具体的出行方式和路线规划
5. 💰 费用：详细的成本预算分解
6. 📸 拍照：推荐最佳拍照点和时间
7. 🎁 购物：当地特产和纪念品推荐
8. ⚠️ 注意事项：天气、文化、安全提醒

请生成包含以下元素的丰富计划：
- 标题使用合适的emoji图标
- 景点描述中插入风景符号
- 每日行程详细到具体时间
- 提供备选方案和天气应对
- 包含实用的预订和联系信息

请用JSON格式返回完整的旅行计划。
    `
}
```

## 🔧 部署和配置

### 1. 数据库迁移
```sql
-- 创建旅行会话表
CREATE TABLE travel_sessions (
    id INT PRIMARY KEY AUTO_INCREMENT,
    session_id VARCHAR(100) UNIQUE NOT NULL,
    user_id INT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'init',
    user_input TEXT,
    basic_requirements TEXT,
    generated_questions TEXT,
    user_answers TEXT,
    requirements_summary TEXT,
    final_description TEXT,                    -- 新增：用户最终确认的描述
    travel_plan LONGTEXT,
    ai_analysis TEXT,
    created_on INT,
    modified_on INT,
    deleted_on INT DEFAULT 0,
    INDEX idx_session_id (session_id),
    INDEX idx_user_id (user_id),
    INDEX idx_status (status)
);

-- 创建问题模板表
CREATE TABLE travel_question_templates (
    id INT PRIMARY KEY AUTO_INCREMENT,
    question_type VARCHAR(50) NOT NULL,
    question_text TEXT NOT NULL,
    options JSON,
    applicable_regions JSON,
    priority INT DEFAULT 0,
    is_active BOOLEAN DEFAULT TRUE,
    created_on INT,
    modified_on INT,
    deleted_on INT DEFAULT 0,
    INDEX idx_question_type (question_type),
    INDEX idx_priority (priority)
);

-- 创建计划缓存表
CREATE TABLE travel_plan_caches (
    id INT PRIMARY KEY AUTO_INCREMENT,
    session_id VARCHAR(100) NOT NULL,
    plan_content LONGTEXT,
    plan_hash VARCHAR(64) NOT NULL,
    expires_at TIMESTAMP,
    created_on INT,
    modified_on INT,
    deleted_on INT DEFAULT 0,
    INDEX idx_session_id (session_id),
    INDEX idx_plan_hash (plan_hash),
    INDEX idx_expires_at (expires_at)
);
```

### 2. 配置文件更新
```ini
# conf/app.ini 中添加
[travel]
# 会话过期时间（小时）
SessionExpireHours = 24
# 计划缓存时间（小时）
PlanCacheHours = 6
# 最大问题数量
MaxQuestionsCount = 8
# 是否启用流式响应
EnableStreaming = true

# conf/gemini.ini 中更新
[gemini]
APIKey = your_gemini_api_key
Model = gemini-2.5-flash
Timeout = 0
EnableThinking = true
EnableStreaming = true
# 旅行规划专用模型配置
TravelPlanningModel = gemini-2.5-flash
TravelPlanningTemperature = 0.7
```

## 📱 前端集成示例

### JavaScript SDK
```javascript
class TravelPlannerAPI {
    constructor(baseURL) {
        this.baseURL = baseURL;
    }

    // 初始化需求
    async initRequirements(userInput, enableThinking = true) {
        const response = await fetch(`${this.baseURL}/api/v1/travel/init-requirements`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ 
                user_input: userInput,
                enable_thinking: enableThinking,
                thinking_detail_level: "detailed"
            })
        });
        return response.json();
    }

    // 总结需求（预览模式）
    async summarizeRequirements(sessionId, answers, enableThinking = false) {
        const response = await fetch(`${this.baseURL}/api/v1/travel/summarize-requirements`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ 
                session_id: sessionId, 
                question_answers: answers,
                enable_thinking: enableThinking
            })
        });
        return response.json();
    }

    // 开始规划（流式）
    async startPlanning(sessionId, finalDescription, callback) {
        const response = await fetch(`${this.baseURL}/api/v1/travel/start-planning`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ 
                session_id: sessionId,
                final_description: finalDescription,  // 用户最终确认的描述
                enable_streaming: true,
                enable_thinking: true 
            })
        });

        const reader = response.body.getReader();
        const decoder = new TextDecoder();

        while (true) {
            const { done, value } = await reader.read();
            if (done) break;
            
            const chunk = decoder.decode(value);
            const lines = chunk.split('\n');
            
            for (const line of lines) {
                if (line.startsWith('data: ')) {
                    const data = JSON.parse(line.slice(6));
                    callback(data);
                }
            }
        }
    }
}

// 使用示例
const api = new TravelPlannerAPI('http://localhost:8000');

// 1. 初始化需求 - 用户输入自然语言，启用思考过程
const userInput = "我想和女朋友从北京去云南大理玩一周，5月1号出发，预算大概七八千块钱，希望能体验当地的白族文化，住一些有特色的民宿，品尝地道美食，节奏不要太紧张，想拍一些好看的照片。";

const initResult = await api.initRequirements(userInput, true);
const sessionId = initResult.data.session_id;

// 显示AI的思考过程
if (initResult.data.thinking_process) {
    console.log('AI需求分析思考过程:');
    initResult.data.thinking_process.analysis_steps.forEach(step => {
        console.log(`${step.thought}: ${step.details}`);
        displayThinkingStep(step);
    });
}

// 2. 用户回答AI生成的个性化问题
const answers = [
    { question_id: 'q1', answer: 'traditional_bai', custom_input: '' },
    { question_id: 'q2', answer: ['bai_cuisine', 'tea_culture'], custom_input: '特别想尝试乳扇和三道茶' },
    { question_id: 'q3', answer: ['tie_dye', 'local_life'], custom_input: '希望能住在当地人家里体验一晚' }
    // ... 更多答案
];

const summary = await api.summarizeRequirements(sessionId, answers, false);

// 检查是否为预览模式，显示可编辑的描述
if (summary.data.is_preview) {
    console.log('预览模式：用户可以编辑需求描述');
    displayEditableDescription({
        sessionId: summary.data.session_id,
        description: summary.data.summary_description,
        nextStep: summary.data.next_step
    });
}

// 3. 用户确认描述后开始规划
function startPlanningWithFinalDescription() {
    const finalDescription = document.getElementById('description-editor').value;
    
    api.startPlanning(sessionId, finalDescription, (data) => {
    if (data.type === 'thinking_start') {
        console.log('开始思考:', data.data.message);
        showThinkingIndicator(data.data.user_profile);
    } else if (data.type === 'thinking_process') {
        console.log(`AI思考中 [${data.data.step}]:`, data.data.message);
        console.log('详细思考:', data.data.details);
        updateThinkingUI({
            step: data.data.step,
            message: data.data.message,
            details: data.data.details,
            insights: data.data.insights,
            confidence: data.data.confidence
        });
    } else if (data.type === 'plan_complete') {
        console.log('规划完成:', data.data.plan_title);
        console.log('思考总结:', data.data.thinking_summary);
        displayTravelPlan(data.data);
        hideThinkingIndicator();
    }
    });
}

// UI辅助函数示例
function displayEditableDescription({sessionId, description, nextStep}) {
    const container = document.getElementById('summary-container');
    container.innerHTML = `
        <div class="summary-card">
            <div class="preview-hint">
                💡 您可以修改下方描述，修改后的内容将影响后续的攻略生成
            </div>
            <textarea id="description-editor" class="editable-description" placeholder="请描述您的旅行需求...">
                ${description}
            </textarea>
            <div class="action-buttons">
                <button class="btn-secondary" onclick="resetDescription()">重置</button>
                <button class="btn-primary" onclick="startPlanningWithFinalDescription()">
                    开始研究
                </button>
            </div>
            <div class="next-step-hint">${nextStep}</div>
        </div>
    `;
}
function displayThinkingStep(step) {
    const thinkingContainer = document.getElementById('thinking-process');
    const stepElement = document.createElement('div');
    stepElement.className = 'thinking-step';
    stepElement.innerHTML = `
        <div class="thinking-icon">🧠</div>
        <div class="thinking-content">
            <h4>${step.thought}</h4>
            <p>${step.details}</p>
            ${step.extracted_keywords ? `<div class="keywords">${step.extracted_keywords.join(', ')}</div>` : ''}
        </div>
    `;
    thinkingContainer.appendChild(stepElement);
}

function updateThinkingUI(thinkingData) {
    const progressBar = document.getElementById('thinking-progress');
    const currentStep = document.getElementById('current-step');
    
    currentStep.innerHTML = `
        <div class="step-message">${thinkingData.message}</div>
        <div class="step-details">${thinkingData.details}</div>
        ${thinkingData.confidence ? `<div class="confidence">置信度: ${(thinkingData.confidence * 100).toFixed(0)}%</div>` : ''}
    `;
    
    // 更新进度条
    const stepMap = {
        'requirement_analysis': 25,
        'resource_matching': 50,
        'itinerary_construction': 75,
        'plan_optimization': 100
    };
    
    if (stepMap[thinkingData.step]) {
        progressBar.style.width = stepMap[thinkingData.step] + '%';
    }
}
```

## 🎯 特色功能亮点

### 1. 🧠 AI智能问题生成
- 基于目的地和用户画像动态生成个性化问题
- 支持多种问题类型：单选、多选、文本输入
- 智能预设选项，同时支持用户自定义

### 2. 🧠 深度思考过程展示
- **全程思考可视化**：三个接口都支持返回详细的AI思考过程
- **多层次思考分析**：
  - 需求解析思考：关键词提取、用户画像分析、目的地匹配
  - 需求总结思考：偏好整合、框架构建、洞察生成
  - 方案规划思考：资源匹配、行程构建、方案优化
- **实时流式展示**：思考过程实时流式返回，用户可以看到AI的分析步骤
- **置信度评估**：每个思考步骤都包含置信度评分
- **决策透明化**：用户可以理解AI为什么做出某些推荐
- **思考质量保证**：通过展示思考过程，确保推荐的合理性和专业性

### 3. 🇨🇳 中国旅游平台数据整合
- 参考携程、马蜂窝、大众点评等主流平台
- 提供实用的预订信息和价格参考
- 结合当地特色和网红景点推荐

### 4. 🎨 丰富的内容呈现
- 标题和内容中使用emoji图标增加趣味性
- 详细的图片拍摄建议和最佳时间
- 文化背景介绍和当地特色体验

### 5. 💡 智能备选方案
- 提供不同预算档次的方案选择
- 天气变化应对策略
- 灵活的行程调整建议

### 6. 🔍 思考过程价值体现
- **专业性验证**：通过思考过程展示AI的专业分析能力
- **用户信任建立**：透明的决策过程增强用户对推荐的信任
- **教育价值**：用户可以学习到旅行规划的专业方法
- **个性化证明**：清晰展示AI如何基于用户需求进行定制化分析
- **质量保障**：思考过程可以帮助识别和纠正潜在的规划问题

## 🔄 优化后的数据流架构

### 📊 **核心改进**
1. **预览模式**: 第二个接口生成可编辑的需求描述预览
2. **用户主导**: 用户可以修改AI生成的描述内容
3. **数据完整**: 修改后的描述成为第三个接口的核心输入
4. **状态管理**: 完整的状态流转 `init → answered → confirmed → planning → completed`

### 🎯 **数据流对比**

#### 原始流程：
```
用户输入 → AI生成问题 → 用户回答 → AI总结 → AI生成计划
```

#### 优化后流程：
```
用户输入 → AI生成问题 → 用户回答 → AI预览描述 → 用户编辑确认 → AI生成计划
                                        ↑                ↓
                                   可编辑预览        最终描述输入
```

### 🎨 **前端交互优化**
- **第二步**: 显示可编辑的需求描述，用户可以修改
- **确认步骤**: 用户修改后点击"开始研究"进入第三步
- **数据传递**: 用户最终确认的描述传递给第三个接口

## 🚀 使用流程

1. **自然语言输入** → 用户用自然语言描述旅行需求
2. **智能解析** → AI提取关键信息并生成个性化问题
3. **深度问答** → 用户回答针对性问题，系统收集详细偏好
4. **需求预览** → AI生成可编辑的需求描述预览
5. **用户确认** → 用户可以修改描述，确认最终需求
6. **方案生成** → AI基于用户最终描述生成详细计划
7. **实时互动** → 流式展示思考过程，增强体验
8. **方案优化** → 提供多种备选方案和调整建议

### 🔄 动态问题生成逻辑

**用户输入示例1**: "我想带父母去西安玩3天，他们年纪大了走不动，主要想看历史文化"
**AI生成问题**: 
- 🏨 老年人友好的住宿偏好？
- 🚗 无障碍交通方式选择？  
- 🏛️ 历史文化景点的参观深度？
- ⏰ 每日活动时间安排？

**用户输入示例2**: "和闺蜜去三亚度假一周，想住海边酒店，做SPA，拍美照"
**AI生成问题**:
- 🏖️ 海景房的具体要求？
- 💆‍♀️ SPA和美容项目偏好？
- 📸 网红拍照地点兴趣？
- 🍹 度假娱乐活动选择？

## 📈 预期效果

### 🎯 **用户体验提升**
- **自然交互**：从自然语言输入到获得专业级旅行计划
- **主动参与**：用户可以修改AI生成的需求描述，增强参与感
- **透明过程**：可以看到AI的思考过程，增强信任度
- **个性定制**：基于用户最终确认的描述生成真正个性化的方案

### 🧠 **智能化程度**
- **智能解析**：AI自动解析需求并生成针对性问题
- **预览优化**：生成可编辑的需求描述预览
- **数据完整**：确保用户修改的内容真正影响最终计划
- **流式体验**：实时展示AI思考过程，增强互动性

### 🎨 **交互体验**
- **编辑自由**：用户可以随时修改需求描述
- **即时反馈**：修改后立即影响后续计划生成
- **状态清晰**：明确的流程状态和进度提示
- **视觉丰富**：emoji图标和清晰的界面布局

### 🔧 **技术优势**
- **数据流完整**：从输入到输出的完整数据链路
- **状态管理**：清晰的数据库状态流转
- **缓存优化**：避免重复计算，提升响应速度
- **扩展性强**：支持各种旅行类型和复杂需求

---

*本功能文档基于现有Go Gin架构设计，充分利用已有的Gemini AI集成能力，为用户提供智能化的旅行规划服务。*