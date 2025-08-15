# DeepSeek集成指南

## 概述

本指南描述了如何将DeepSeek AI模型集成到深度定制旅行功能中。DeepSeek是一个强大的AI模型，现在已经成功集成到我们的多AI服务架构中，作为优先级最高的AI服务。

## 🚀 功能特性

### 1. 完整的DeepSeek支持
- **主要模型**: deepseek-chat（对话模型）
- **代码模型**: deepseek-coder（代码生成）
- **推理模型**: deepseek-reasoning（逻辑推理，Beta版）

### 2. 灵活的配置管理
- 基于INI文件的配置系统
- 热加载配置支持
- 详细的参数调优选项

### 3. 优先级策略
- **服务优先级**: DeepSeek → OpenAI → Gemini → 基础规则
- 自动容错和服务切换
- 透明的服务降级

## 📁 配置文件

### `/conf/deepseek.ini`

```ini
[deepseek]
# DeepSeek API配置
APIKey = 

# API基础URL
BaseURL = https://api.deepseek.com

# 模型配置
Model = deepseek-chat

# 模型参数
Temperature = 0.7
MaxTokens = 2000
TopP = 0.95
FrequencyPenalty = 0.0
PresencePenalty = 0.0

# 超时和重试配置
Timeout = 60
MaxRetries = 3
RetryDelay = 1

# 其他配置
EnableStreaming = true
DebugMode = false
RateLimitRPM = 10
```

## 🔧 配置说明

### 必需配置
| 参数 | 说明 | 示例 |
|------|------|------|
| `APIKey` | DeepSeek API密钥 | `sk-your-deepseek-api-key` |
| `BaseURL` | API基础地址 | `https://api.deepseek.com` |
| `Model` | 使用的模型 | `deepseek-chat` |

### 模型参数
| 参数 | 范围 | 默认值 | 说明 |
|------|------|--------|------|
| `Temperature` | 0.0-2.0 | 0.7 | 控制输出随机性 |
| `MaxTokens` | 1-4096 | 2000 | 最大输出长度 |
| `TopP` | 0.0-1.0 | 0.95 | 核采样参数 |
| `FrequencyPenalty` | -2.0-2.0 | 0.0 | 频率惩罚 |
| `PresencePenalty` | -2.0-2.0 | 0.0 | 存在惩罚 |

### 性能配置
| 参数 | 说明 | 默认值 |
|------|------|--------|
| `Timeout` | 请求超时（秒） | 60 |
| `MaxRetries` | 最大重试次数 | 3 |
| `RetryDelay` | 重试延迟（秒） | 1 |
| `RateLimitRPM` | 速率限制（每分钟请求数） | 10 |

## 🛠️ 设置步骤

### 1. 获取API密钥
1. 访问 [DeepSeek官网](https://platform.deepseek.com/)
2. 注册账号并获取API密钥
3. 复制API密钥

### 2. 配置API密钥
编辑 `conf/deepseek.ini` 文件：
```ini
[deepseek]
APIKey = sk-your-deepseek-api-key-here
```

### 3. 重启服务
```bash
# 停止现有服务
pkill -f "./main"

# 重新编译和启动
go build -o main .
./main
```

### 4. 验证配置
```bash
curl -X POST "http://localhost:8000/api/v1/test/langchain" \
  -H "Content-Type: application/json" \
  -d '{"user_input": "测试DeepSeek", "test_mode": "comparison"}' \
  | jq '.data.comparison.deepseek_service'
```

## 📊 使用示例

### 1. 基础测试
```bash
# 测试DeepSeek服务状态
curl -X POST "http://localhost:8000/api/v1/test/langchain" \
  -H "Content-Type: application/json" \
  -d '{
    "user_input": "我想去北京旅游",
    "test_mode": "direct"
  }'
```

### 2. AI服务演示
```bash
# 演示多AI服务支持，指定使用DeepSeek
curl -X POST "http://localhost:8000/api/v1/demo/ai-services" \
  -H "Content-Type: application/json" \
  -d '{
    "user_input": "旅游计划需求",
    "ai_provider": "deepseek"
  }'
```

### 3. 深度旅行功能
```bash
# 深度旅行初始化（自动使用DeepSeek）
curl -X POST "http://localhost:8000/api/v1/deep-travel/init" \
  -H "Content-Type: application/json" \
  -d '{
    "user_input": "我想去上海旅游3天",
    "personalization_level": "detailed"
  }'
```

## 🔄 工作流集成

### AI服务选择流程
```
用户请求 
    ↓
尝试DeepSeek服务
    ↓ (失败)
尝试OpenAI服务  
    ↓ (失败)
使用Gemini服务
    ↓ (失败)
基础规则解析
```

### DeepSeek应用场景
1. **需求提取**: 从用户输入中提取结构化旅行需求
2. **交互问题生成**: 生成个性化的深度交互问题
3. **需求总结**: 智能总结用户的旅行需求
4. **AI洞察**: 提供个性化的旅行建议

## 📈 性能监控

### 日志信息
服务启动时会显示DeepSeek配置信息：
```
🔧 DeepSeek配置加载成功:
📍 模型: deepseek-chat
📍 Base URL: https://api.deepseek.com
📍 Temperature: 0.70
📍 Max Tokens: 2000
📍 Timeout: 1m0s
📍 API密钥: sk-xxx***
```

### 服务创建日志
```
🏭 创建AI服务 - 类型: langchain, 提供商: deepseek
🔧 创建Langchain AI服务 - 提供商: deepseek, 模型: deepseek-chat
🚀 创建DeepSeek LLM - 模型: deepseek-chat
✅ DeepSeek LLM配置完成
✅ Langchain AI服务创建成功
```

## 🔧 高级配置

### 环境变量支持
也可以通过环境变量配置：
```bash
export AI_PROVIDER=deepseek
export AI_MODEL_NAME=deepseek-chat
export AI_TEMPERATURE=0.7
```

### 代理配置
如果需要使用代理访问DeepSeek API：
```ini
[deepseek]
ProxyURL = http://your-proxy-server:port
```

### 调试模式
启用详细的调试日志：
```ini
[deepseek]
DebugMode = true
```

## 🚨 故障排查

### 常见问题

#### 1. API密钥未配置
**错误**: `DeepSeek配置无效，请检查API密钥和配置文件`
**解决**: 确保在 `conf/deepseek.ini` 中配置了正确的API密钥

#### 2. 网络连接问题
**错误**: `创建LLM失败: connection timeout`
**解决**: 检查网络连接或配置代理

#### 3. 配置文件未找到
**错误**: `无法加载DeepSeek配置文件`
**解决**: 确保 `conf/deepseek.ini` 文件存在

#### 4. 速率限制
**错误**: `rate limit exceeded`
**解决**: 调整 `RateLimitRPM` 参数或升级API套餐

### 诊断工具
使用测试接口进行诊断：
```bash
curl -X POST "http://localhost:8000/api/v1/test/langchain" \
  -H "Content-Type: application/json" \
  -d '{"test_mode": "comparison"}' | jq '.data'
```

## 🔮 未来扩展

### 计划中的功能
1. **流式响应**: 实时显示AI生成过程
2. **模型切换**: 根据任务类型自动选择最适合的模型
3. **成本优化**: 智能路由以降低API调用成本
4. **批处理**: 批量处理多个请求

### 模型升级
当DeepSeek发布新模型时，只需更新配置文件：
```ini
[deepseek]
Model = deepseek-v2-chat  # 新模型
```

## 📚 相关文档

- [AI服务架构升级文档](./ai-service-architecture-upgrade.md)
- [DeepSeek官方API文档](https://platform.deepseek.com/api-docs)
- [Langchaingo文档](https://github.com/tmc/langchaingo)

## 💡 最佳实践

1. **API密钥安全**: 不要在代码中硬编码API密钥
2. **错误处理**: 始终处理API调用失败的情况
3. **速率限制**: 合理设置请求频率避免触发限制
4. **监控**: 定期检查API使用情况和成本
5. **备用方案**: 确保有可用的备用AI服务

---

DeepSeek集成为深度定制旅行功能带来了更强大的AI能力，通过合理配置和使用，可以显著提升用户体验和服务质量。