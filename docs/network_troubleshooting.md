# Gemini API 网络故障排除指南

## 问题描述

在网页中使用Gemini正常，但通过Go程序调用Gemini API时出现网络超时错误。

## 诊断结果

通过测试程序发现：
- ❌ 无法连接到Google DNS (8.8.8.8)
- ❌ 无法连接到Google主页
- ❌ 无法连接到Gemini API端点
- ✅ Gemini客户端创建成功
- ❌ API调用超时

## 可能原因

### 1. 代理设置问题
**现象**: 浏览器可以访问，但Go程序无法访问

**解决方案**:
```bash
# 设置HTTP代理环境变量
export HTTP_PROXY=http://your-proxy:port
export HTTPS_PROXY=http://your-proxy:port

# 或者在代码中设置代理
```

### 2. 防火墙设置
**现象**: 本地防火墙阻止了Go程序的网络访问

**解决方案**:
- 检查macOS防火墙设置
- 允许Go程序通过防火墙
- 检查企业网络策略

### 3. DNS解析问题
**现象**: DNS解析失败

**解决方案**:
```bash
# 检查DNS设置
nslookup generativelanguage.googleapis.com

# 使用Google DNS
echo "nameserver 8.8.8.8" | sudo tee -a /etc/resolv.conf
echo "nameserver 8.8.4.4" | sudo tee -a /etc/resolv.conf
```

### 4. 网络连接问题
**现象**: 网络连接不稳定

**解决方案**:
- 检查网络连接
- 尝试使用VPN
- 检查网络运营商是否屏蔽了Google服务

## 临时解决方案

### 1. 使用代理
如果你有代理服务器，可以设置环境变量：

```bash
# 设置代理
export HTTP_PROXY=http://127.0.0.1:7890
export HTTPS_PROXY=http://127.0.0.1:7890

# 运行程序
go run main.go
```

### 2. 使用VPN
- 连接VPN服务
- 确保可以访问Google服务
- 重新运行程序

### 3. 修改网络配置
在代码中添加代理支持：

```go
// 在gemini.go中添加代理支持
import (
    "golang.org/x/net/proxy"
)

func NewClient() *Client {
    // 创建代理拨号器
    dialer, err := proxy.SOCKS5("tcp", "127.0.0.1:1080", nil, proxy.Direct)
    if err != nil {
        log.Printf("代理设置失败: %v", err)
    }
    
    // 创建自定义传输
    transport := &http.Transport{
        Dial: dialer.Dial,
    }
    
    // 创建HTTP客户端
    httpClient := &http.Client{
        Transport: transport,
        Timeout: 5 * time.Minute,
    }
    
    // 使用自定义HTTP客户端
    clientConfig := &genai.ClientConfig{
        APIKey: config.APIKey,
        HTTPClient: httpClient,
    }
    
    // ... 其余代码
}
```

## 验证步骤

### 1. 基本网络测试
```bash
# 测试基本连接
curl -I https://www.google.com

# 测试Gemini API端点
curl -I https://generativelanguage.googleapis.com/v1beta/models
```

### 2. 使用测试程序
```bash
# 运行网络诊断
./test_gemini
```

### 3. 检查环境变量
```bash
# 检查代理设置
echo $HTTP_PROXY
echo $HTTPS_PROXY

# 检查DNS设置
cat /etc/resolv.conf
```

## 常见错误及解决方案

### 错误1: `dial tcp: i/o timeout`
**原因**: 网络连接超时
**解决**: 检查网络连接，使用代理或VPN

### 错误2: `context deadline exceeded`
**原因**: 请求超时
**解决**: 增加超时时间，检查网络稳定性

### 错误3: `no such host`
**原因**: DNS解析失败
**解决**: 修改DNS设置，使用Google DNS

### 错误4: `connection refused`
**原因**: 防火墙阻止
**解决**: 检查防火墙设置，允许程序访问网络

## 预防措施

1. **网络监控**: 定期检查网络连接状态
2. **代理配置**: 配置可靠的代理服务器
3. **错误处理**: 在代码中添加重试机制
4. **日志记录**: 详细记录网络错误信息

## 联系支持

如果问题仍然存在，请提供以下信息：
- 操作系统版本
- Go版本
- 网络环境（家庭/企业）
- 错误日志
- 网络诊断结果 