# 🔄 AI旅行计划定制智能体 - 数据流设计

## 📊 优化后的数据流架构

### 🎯 设计原则
- **前端可编辑**: 用户可以修改AI生成的需求描述
- **数据完整性**: 用户修改后的内容会影响后续计划生成
- **预览模式**: 接口2提供预览，接口3使用最终确认的内容

### 🔄 完整数据流

```mermaid
graph TD
    A[用户输入自然语言] --> B[接口1: 需求初始化]
    B --> C[AI生成个性化问题]
    C --> D[用户回答问题]
    D --> E[接口2: 需求总结预览]
    E --> F[AI生成描述预览]
    F --> G[前端展示可编辑描述]
    G --> H{用户是否修改?}
    H -->|修改| I[用户编辑描述]
    H -->|不修改| J[使用AI原始描述]
    I --> K[接口3: 开始规划]
    J --> K
    K --> L[AI基于最终描述生成计划]
    L --> M[流式返回详细攻略]
```

## 📋 接口设计调整

### 接口1: 需求初始化 ✅
**状态**: 无变化
- 输入: 用户自然语言
- 输出: 个性化问题
- 数据库状态: `init`

### 接口2: 需求总结预览 🔄 已调整
**变化**: 改为预览模式
- 输入: 会话ID + 问题答案
- 输出: **可编辑的描述预览** + 结构化数据
- 数据库状态: `answered` (不保存summary，等最终确认)
- 新增字段: `is_preview: true`

```json
{
  "data": {
    "session_id": "travel_session_xxx",
    "summary_description": "用户可编辑的描述文本",
    "is_preview": true,
    "requirements_summary": { /* 结构化数据 */ },
    "ai_insights": "AI洞察",
    "next_step": "确认描述后点击开始研究"
  }
}
```

### 接口3: 开始规划 🆕 新设计
**核心变化**: 接收用户最终确认的描述
- 输入: 会话ID + **用户最终描述**
- 处理: 基于最终描述生成详细计划
- 输出: 流式返回攻略
- 数据库状态: `confirmed` → `planning` → `completed`

```json
{
  "session_id": "travel_session_xxx",
  "final_description": "用户最终确认的描述（可能是修改后的）",
  "enable_streaming": true,
  "enable_thinking": true,
  "planning_depth": "detailed"
}
```

## 🗄️ 数据库状态管理

### 状态流转
```
init → answered → confirmed → planning → completed
  ↓       ↓          ↓          ↓          ↓
接口1   接口2      接口3开始   接口3进行   接口3完成
```

### 新增字段
- `final_description`: 用户最终确认的描述（TEXT类型）
- 状态新增: `answered`, `confirmed`

## 🎨 前端交互流程

### 1. 需求总结页面
```javascript
// 接收接口2的响应
const summaryResult = await api.summarizeRequirements(sessionId, answers);

// 展示可编辑的描述
document.getElementById('description-editor').innerHTML = `
  <textarea id="user-description" editable>
    ${summaryResult.data.summary_description}
  </textarea>
  <div class="preview-hint">
    💡 您可以修改上述描述，修改后的内容将影响后续的攻略生成
  </div>
  <div class="action-buttons">
    <button onclick="editDescription()">修改方案</button>
    <button onclick="startPlanning()">开始研究</button>
  </div>
`;
```

### 2. 开始规划
```javascript
function startPlanning() {
  const finalDescription = document.getElementById('user-description').value;
  
  // 调用接口3，传入用户最终确认的描述
  api.startPlanning({
    session_id: sessionId,
    final_description: finalDescription,
    enable_streaming: true
  });
}
```

## 🔧 技术实现要点

### 1. 接口2优化
- ✅ 添加 `is_preview: true` 标识
- ✅ 只保存用户答案，不保存summary
- ✅ 状态更新为 `answered`

### 2. 接口3准备
- 🔄 接收 `final_description` 参数
- 🔄 保存最终描述到数据库
- 🔄 基于最终描述生成计划
- 🔄 支持流式响应

### 3. 数据库迁移
```sql
-- 添加最终描述字段
ALTER TABLE travel_sessions 
ADD COLUMN final_description TEXT COMMENT '用户最终确认的描述';

-- 更新状态枚举
-- status: init/answered/confirmed/planning/completed
```

## 🎯 优势总结

### 1. **用户体验优化**
- 用户可以修改AI生成的描述
- 修改内容直接影响后续计划生成
- 提供清晰的编辑提示和预览模式

### 2. **数据流完整性**
- 每个阶段的数据都有明确的用途
- 用户修改不会丢失
- 支持回溯和重新生成

### 3. **技术架构清晰**
- 预览模式和确认模式分离
- 数据库状态管理完善
- API职责明确

### 4. **灵活性增强**
- 支持用户个性化需求
- AI生成内容可调整
- 流式生成基于最终确认内容

---

**这种设计确保了用户修改的描述能够真正影响到最终的旅行计划生成，提供了更好的个性化体验。** 🚀