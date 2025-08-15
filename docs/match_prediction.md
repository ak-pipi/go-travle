# 足球比赛预测功能

## 功能描述

这个功能通过调用 Google Gemini API 来预测两支足球队的比赛结果。系统会分析球队的历史数据、当前状态、球员情况等因素，给出详细的预测结果。

## 配置说明

### 1. 获取 Gemini API 密钥

1. 访问 [Google AI Studio](https://makersuite.google.com/app/apikey)
2. 登录你的 Google 账户
3. 点击 "Create API Key" 创建新的 API 密钥
4. 复制生成的 API 密钥

### 2. 配置 API 密钥

有两种方式配置 API 密钥：

#### 方式一：环境变量（推荐）
```bash
export GEMINI_API_KEY="your_actual_api_key_here"
```

#### 方式二：配置文件
编辑 `conf/gemini.ini` 文件：
```ini
[gemini]
APIKey = your_actual_api_key_here
BaseURL = https://generativelanguage.googleapis.com/v1beta
Model = gemini-pro
Timeout = 30
```

## API 接口

### 预测比赛结果

**接口地址：** `POST /api/v1/match-prediction`

**请求参数：**
```json
{
  "team1": "巴塞罗那",
  "team2": "皇家马德里"
}
```

**响应示例：**
```json
{
  "code": 200,
  "msg": "ok",
  "data": {
    "team1": "巴塞罗那",
    "team2": "皇家马德里",
    "prediction": {
      "prediction": "主队胜",
      "confidence": 75,
      "score": "2-1",
      "analysis": "巴塞罗那在主场表现强势，最近状态良好...",
      "key_factors": [
        "主场优势",
        "近期状态",
        "历史交锋"
      ]
    }
  }
}
```

## 使用示例

### 使用 curl 测试

```bash
# 预测巴塞罗那 vs 皇家马德里
curl -X POST http://localhost:8000/api/v1/match-prediction \
  -H "Content-Type: application/json" \
  -d '{
    "team1": "巴塞罗那",
    "team2": "皇家马德里"
  }'
```

### 使用 JavaScript 测试

```javascript
fetch('http://localhost:8000/api/v1/match-prediction', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
  },
  body: JSON.stringify({
    team1: '巴塞罗那',
    team2: '皇家马德里'
  })
})
.then(response => response.json())
.then(data => console.log(data));
```

### 使用 Python 测试

```python
import requests
import json

url = "http://localhost:8000/api/v1/match-prediction"
data = {
    "team1": "巴塞罗那",
    "team2": "皇家马德里"
}

response = requests.post(url, json=data)
print(json.dumps(response.json(), indent=2, ensure_ascii=False))
```

## 错误处理

### 常见错误

1. **API 密钥错误**
   ```json
   {
     "code": 500,
     "msg": "error",
     "data": {
       "error": "预测服务暂时不可用: Gemini API error: API key not valid"
     }
   }
   ```

2. **参数错误**
   ```json
   {
     "code": 400,
     "msg": "请求参数错误",
     "data": null
   }
   ```

3. **网络错误**
   ```json
   {
     "code": 500,
     "msg": "error",
     "data": {
       "error": "预测服务暂时不可用: failed to send request: timeout"
     }
   }
   ```

## 注意事项

1. **API 限制**：Gemini API 有调用频率限制，请合理使用
2. **网络要求**：需要能够访问 Google 的 API 服务
3. **数据准确性**：预测结果仅供参考，不构成投资建议
4. **成本控制**：API 调用会产生费用，请注意控制使用量

## 扩展功能

可以考虑添加以下功能：

1. **缓存机制**：缓存相同球队的预测结果
2. **历史记录**：保存预测历史
3. **多语言支持**：支持不同语言的球队名称
4. **预测准确率统计**：统计历史预测的准确率
5. **更多体育项目**：扩展到篮球、网球等其他体育项目 