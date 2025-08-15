# AI服务架构升级文档

## 概述

本文档描述了深度定制旅行功能的AI服务架构升级，从单一Gemini API升级到支持多种AI模型的Langchaingo框架集成。

## 升级背景

原有系统仅支持Gemini API，虽然功能完善，但在AI模型选择上缺乏灵活性。为了：
- 支持更多AI模型（OpenAI、Anthropic、Ollama等）
- 提供更好的容错机制
- 保持现有功能的稳定性
- 为用户提供更多选择

我们引入了Langchaingo框架，同时保持了现有的Gemini实现作为备用。

## 新架构特性

### 1. 多AI服务支持

#### 支持的AI提供商
- **OpenAI**: GPT-4、GPT-3.5-turbo、GPT-4-turbo等
- **Gemini**: 作为稳定的备用服务（保持原有实现）
- **未来支持**: Anthropic Claude、Ollama本地模型等

#### AI服务工厂模式
```go
// 创建AI工厂
factory := ai.NewFactory()

// 创建OpenAI服务
openaiService, err := factory.CreateOpenAIService("gpt-3.5-turbo")

// 创建通用服务
service, err := factory.CreateService(ai.ServiceTypeLangchain, config)
```

### 2. 三层容错机制

系统采用三层容错策略，确保功能始终可用：

1. **主要服务**: Langchain AI（支持多种模型）
2. **备用服务**: Gemini API（稳定可靠）
3. **保底机制**: 基于规则的解析（始终可用）

```go
// 需求提取的容错流程
func (dts *DeepTravelService) extractRequirementsWithAI(userInput string, enableThinking bool) (map[string]interface{}, error) {
    baseRequirements := dts.parseRequirementsFromText(userInput)
    
    // 优先使用Langchain
    if dts.aiService != nil {
        return dts.extractRequirementsWithLangchain(userInput, baseRequirements)
    }
    
    // 备用使用Gemini
    if dts.geminiClient != nil {
        return dts.extractRequirementsWithGemini(userInput, baseRequirements)
    }
    
    // 保底使用基础解析
    return baseRequirements, nil
}
```

### 3. 配置管理

#### 环境变量配置
```bash
# AI服务配置
AI_PROVIDER=openai           # AI提供商
OPENAI_API_KEY=sk-xxx       # OpenAI API密钥
AI_MODEL_NAME=gpt-3.5-turbo # 模型名称
AI_TEMPERATURE=0.7          # 温度参数
AI_MAX_TOKENS=2000          # 最大tokens
AI_BASE_URL=                # 自定义API地址（可选）
```

#### 配置加载
```go
// 从环境变量加载配置
config := ai.LoadConfigFromEnv()

// 从配置文件加载（未来支持）
config := ai.LoadConfigFromFile()
```

## 实现细节

### 1. AI服务接口
```go
type AIService interface {
    GenerateText(ctx context.Context, prompt string) (string, error)
    GenerateStructuredResponse(ctx context.Context, prompt string, schema interface{}) (string, error)
    GetModelInfo() ModelInfo
}
```

### 2. 深度旅行服务升级
```go
type DeepTravelService struct {
    geminiClient    *gemini.Client     // 保持现有Gemini实现
    aiService       ai.AIService       // 新的AI服务（Langchain）
    aiFactory       *ai.Factory        // AI服务工厂
    researchService *ResearchService
}
```

### 3. 功能模块改造

#### 需求提取
- Langchain AI提取 → Gemini提取 → 关键词解析

#### 交互问题生成
- Langchain AI生成 → Gemini生成 → 规则生成

#### 需求总结
- Langchain AI总结 → Gemini总结 → 基础总结

#### AI洞察生成
- Langchain AI洞察 → Gemini洞察 → 规则洞察

## API接口

### 1. 演示接口
```bash
# 多AI服务演示
POST /api/v1/demo/ai-services
{
  "user_input": "我想去北京旅游5天",
  "ai_provider": "auto"  # auto/openai/gemini
}
```

### 2. 测试接口
```bash
# Langchain服务测试
POST /api/v1/test/langchain
{
  "user_input": "旅行需求文本",
  "test_mode": "comparison"  # direct/service/comparison
}
```

### 3. 深度旅行接口（无需修改）
```bash
# 现有接口保持不变，自动使用新的AI服务架构
POST /api/v1/deep-travel/init
POST /api/v1/deep-travel/interact
POST /api/v1/deep-travel/research
POST /api/v1/deep-travel/report
```

## 技术优势

### 1. 灵活性
- 支持多种AI模型
- 易于添加新的AI提供商
- 统一的API接口

### 2. 可靠性
- 三层容错机制
- 自动服务切换
- 始终保证功能可用

### 3. 性能
- 保持原有性能
- 更好的错误处理
- 支持流式响应

### 4. 维护性
- 模块化设计
- 清晰的接口定义
- 易于测试和调试

## 配置指南

### 1. 基础配置（仅使用Gemini）
无需额外配置，系统会自动使用现有的Gemini服务。

### 2. OpenAI配置
```bash
export OPENAI_API_KEY="sk-your-openai-api-key"
export AI_MODEL_NAME="gpt-3.5-turbo"
export AI_TEMPERATURE="0.7"
```

### 3. 自定义配置
```bash
export AI_PROVIDER="openai"
export AI_MAX_TOKENS="2000"
export AI_BASE_URL="https://api.openai.com/v1"  # 自定义端点
```

## 测试验证

### 1. 功能测试
```bash
# 测试AI服务状态
curl -X POST "http://localhost:8000/api/v1/test/langchain" \
  -H "Content-Type: application/json" \
  -d '{"user_input": "测试文本", "test_mode": "comparison"}'

# 测试多AI服务支持
curl -X POST "http://localhost:8000/api/v1/demo/ai-services" \
  -H "Content-Type: application/json" \
  -d '{"user_input": "旅行需求", "ai_provider": "auto"}'
```

### 2. 深度旅行功能测试
```bash
# 现有功能保持不变
curl -X POST "http://localhost:8000/api/v1/deep-travel/init" \
  -H "Content-Type: application/json" \
  -d '{"user_input": "我想去上海旅游", "personalization_level": "detailed"}'
```

## 升级影响

### 1. 向后兼容
- 所有现有API保持不变
- Gemini功能完全保留
- 基础功能始终可用

### 2. 性能影响
- 无性能下降
- 新增容错机制提升稳定性
- 支持更优秀的AI模型

### 3. 部署要求
- 无额外部署要求
- 可选配置OpenAI密钥
- 渐进式功能启用

## 未来扩展

### 1. 更多AI提供商
- Anthropic Claude系列
- Ollama本地模型
- 华为云、阿里云等国产模型

### 2. 高级功能
- 流式响应
- 模型切换策略
- 成本优化

### 3. 管理功能
- 模型使用统计
- 性能监控
- 配置管理界面

## 总结

本次升级成功实现了从单一AI服务到多AI服务架构的迁移，在提供更多选择和更强容错能力的同时，保持了系统的稳定性和向后兼容性。用户可以根据需要选择使用不同的AI服务，而开发者可以轻松扩展支持更多的AI模型。

该架构为深度定制旅行功能提供了坚实的技术基础，确保能够持续提供高质量的AI驱动服务。