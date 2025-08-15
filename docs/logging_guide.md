# 日志查看指南

## 概述

本项目已经添加了详细的日志输出，可以帮助你调试和监控API请求的处理过程。

## 日志输出位置

### 1. 控制台输出（推荐用于开发调试）

当你在终端中运行 `go run main.go` 时，所有的日志都会直接输出到控制台。

**查看方法：**
```bash
# 启动服务器
go run main.go

# 在另一个终端窗口测试接口
curl -X POST http://localhost:8000/api/v1/match-prediction \
  -H "Content-Type: application/json" \
  -d '{"team1": "巴塞罗那", "team2": "皇家马德里"}'
```

### 2. 日志文件（推荐用于生产环境）

项目配置了日志文件输出，日志文件位置：
- 日志目录：`runtime/logs/`
- 日志文件：`runtime/logs/app.log`

**查看方法：**
```bash
# 实时查看日志文件
tail -f runtime/logs/app.log

# 查看最近的日志
tail -n 100 runtime/logs/app.log

# 搜索特定请求的日志
grep "req_1234567890" runtime/logs/app.log
```

## 日志格式说明

### 请求ID格式
每个请求都有一个唯一的ID，格式为：`req_<时间戳>`
例如：`req_1732874567890123456`

### 日志级别和图标
- 🏈 请求开始
- 📍 请求信息（IP、方法、路径）
- 🔍 参数解析
- ✅ 成功操作
- ❌ 错误操作
- 🔧 配置/初始化
- 🚀 API调用
- 📡 网络请求
- 📊 状态信息
- ⏱️ 时间统计
- 📝 内容信息
- 🎉 请求完成

## 示例日志输出

### 成功的请求日志
```
[req_1732874567890123456] 🏈 开始处理比赛预测请求
[req_1732874567890123456] 📍 客户端IP: ::1
[req_1732874567890123456] 📍 请求方法: POST
[req_1732874567890123456] 📍 请求路径: /api/v1/match-prediction
[req_1732874567890123456] 🔍 开始解析请求参数
[req_1732874567890123456] ✅ 参数解析成功 - 主队: 巴塞罗那, 客队: 皇家马德里
[req_1732874567890123456] 🔧 创建Gemini客户端
[req_1732874567890123456] ✅ Gemini客户端创建成功
[req_1732874567890123456] 🚀 开始调用Gemini API生成预测
🔧 构建Gemini API请求URL
📍 API URL: https://generativelanguage.googleapis.com/v1beta/models/gemini-pro:generateContent?key=xxx
📝 序列化请求体
✅ 请求体序列化成功，大小: 1234字节
🚀 创建HTTP请求
✅ HTTP请求创建成功
📡 发送HTTP请求到Gemini API
✅ HTTP请求发送成功
📊 HTTP状态码: 200
⏱️ 请求耗时: 2.5s
📖 读取响应体
✅ 响应体读取成功，大小: 5678字节
🔍 解析JSON响应
✅ JSON响应解析成功
✅ 成功获取生成内容，长度: 1234字符
[req_1732874567890123456] ✅ Gemini API调用成功
[req_1732874567890123456] ⏱️ API调用耗时: 2.5s
[req_1732874567890123456] 📝 预测结果长度: 1234字符
[req_1732874567890123456] 🎉 请求处理完成
[req_1732874567890123456] ⏱️ 总耗时: 2.6s
```

### 失败的请求日志
```
[req_1732874567890123456] 🏈 开始处理比赛预测请求
[req_1732874567890123456] 📍 客户端IP: ::1
[req_1732874567890123456] 📍 请求方法: POST
[req_1732874567890123456] 📍 请求路径: /api/v1/match-prediction
[req_1732874567890123456] 🔍 开始解析请求参数
[req_1732874567890123456] ✅ 参数解析成功 - 主队: 巴塞罗那, 客队: 皇家马德里
[req_1732874567890123456] 🔧 创建Gemini客户端
[req_1732874567890123456] ✅ Gemini客户端创建成功
[req_1732874567890123456] 🚀 开始调用Gemini API生成预测
🔧 构建Gemini API请求URL
📍 API URL: https://generativelanguage.googleapis.com/v1beta/models/gemini-pro:generateContent?key=xxx
📝 序列化请求体
✅ 请求体序列化成功，大小: 1234字节
🚀 创建HTTP请求
✅ HTTP请求创建成功
📡 发送HTTP请求到Gemini API
❌ HTTP请求发送失败: context deadline exceeded
⏱️ 请求耗时: 30s
[req_1732874567890123456] ❌ Gemini API调用失败: failed to send request: context deadline exceeded
[req_1732874567890123456] ⏱️ API调用耗时: 30s
```

## 调试技巧

### 1. 按请求ID过滤日志
```bash
# 查找特定请求的所有日志
grep "req_1732874567890123456" runtime/logs/app.log
```

### 2. 按操作类型过滤日志
```bash
# 查看所有错误
grep "❌" runtime/logs/app.log

# 查看所有成功操作
grep "✅" runtime/logs/app.log

# 查看所有API调用
grep "🚀" runtime/logs/app.log
```

### 3. 按时间范围过滤日志
```bash
# 查看最近5分钟的日志
tail -f runtime/logs/app.log | grep "$(date '+%Y/%m/%d %H:%M')"
```

### 4. 性能分析
```bash
# 查找耗时超过5秒的请求
grep "⏱️ 总耗时:" runtime/logs/app.log | grep -E "([5-9]\.|1[0-9]\.|2[0-9]\.|3[0-9]\.)s"
```

## 生产环境建议

### 1. 日志轮转
建议配置日志轮转，避免日志文件过大：
```bash
# 使用logrotate
sudo logrotate /etc/logrotate.d/your-app
```

### 2. 日志级别
在生产环境中，可以考虑调整日志级别，减少不必要的输出。

### 3. 监控告警
可以基于日志内容设置监控告警：
- API调用失败率
- 响应时间超时
- 错误频率

## 常见问题

### Q: 为什么看不到日志输出？
A: 确保服务器正在运行，并且日志级别设置正确。

### Q: 如何减少日志输出？
A: 可以注释掉或删除不需要的log.Printf语句。

### Q: 日志文件在哪里？
A: 默认在 `runtime/logs/app.log`，具体位置取决于项目配置。

### Q: 如何自定义日志格式？
A: 可以修改 `pkg/logging/log.go` 文件中的日志配置。 