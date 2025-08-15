package main

import (
	"log"
	"net/http"
	"strings"
	"time"

	"go-gin-example/pkg/gemini"
)

func main() {
	log.Printf("🚀 开始Gemini连接诊断测试")
	log.Printf("⏰ 测试时间: %s", time.Now().Format("2006-01-02 15:04:05"))

	// 1. 网络连接诊断
	log.Printf("\n%s", strings.Repeat("=", 50))
	log.Printf("第1步: 网络连接诊断")
	log.Printf("%s", strings.Repeat("=", 50))

	// 直接调用网络测试函数
	testNetworkConnection()

	// 2. 简单请求测试
	log.Printf("\n%s", strings.Repeat("=", 50))
	log.Printf("第2步: 简单请求测试")
	log.Printf("%s", strings.Repeat("=", 50))

	// 直接调用简单请求测试
	testSimpleRequest()

	log.Printf("\n%s", strings.Repeat("=", 50))
	log.Printf("诊断完成")
	log.Printf("%s", strings.Repeat("=", 50))
}

// testNetworkConnection 测试网络连接
func testNetworkConnection() {
	log.Printf("🔍 开始网络连接诊断...")

	// 测试基本网络连接
	testBasicConnection()

	// 测试Gemini API端点
	testGeminiAPI()

	// 测试API密钥有效性
	testAPIKey()
}

// testBasicConnection 测试基本网络连接
func testBasicConnection() {
	log.Printf("🌐 测试基本网络连接...")

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	// 测试Google DNS
	resp, err := client.Get("https://8.8.8.8")
	if err != nil {
		log.Printf("❌ 无法连接到Google DNS (8.8.8.8): %v", err)
	} else {
		log.Printf("✅ 基本网络连接正常")
		resp.Body.Close()
	}

	// 测试Google主页
	resp, err = client.Get("https://www.google.com")
	if err != nil {
		log.Printf("❌ 无法连接到Google主页: %v", err)
	} else {
		log.Printf("✅ Google主页连接正常")
		resp.Body.Close()
	}
}

// testGeminiAPI 测试Gemini API端点
func testGeminiAPI() {
	log.Printf("🤖 测试Gemini API端点...")

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	// 测试Gemini API基础URL
	url := "https://generativelanguage.googleapis.com/v1beta/models"
	resp, err := client.Get(url)
	if err != nil {
		log.Printf("❌ 无法连接到Gemini API: %v", err)
		log.Printf("📍 测试URL: %s", url)
	} else {
		log.Printf("✅ Gemini API端点连接正常")
		log.Printf("📊 响应状态码: %d", resp.StatusCode)
		resp.Body.Close()
	}
}

// testAPIKey 测试API密钥有效性
func testAPIKey() {
	log.Printf("🔑 测试API密钥有效性...")

	client := gemini.NewClient()
	if client == nil {
		log.Printf("❌ 无法创建Gemini客户端")
		log.Printf("⚠️ 可能原因:")
		log.Printf("   - API密钥无效或过期")
		log.Printf("   - 网络连接问题")
		return
	}

	log.Printf("✅ Gemini客户端创建成功")
	log.Printf("🔑 API密钥格式正确")
	log.Printf("📝 注意: 完整验证需要实际API调用")
}

// testSimpleRequest 测试简单请求
func testSimpleRequest() {
	log.Printf("🧪 测试简单Gemini请求...")

	client := gemini.NewClient()
	if client == nil {
		log.Printf("❌ 无法创建Gemini客户端")
		return
	}

	// 测试简单请求
	prompt := "请简单介绍一下自己，用一句话回答。"

	log.Printf("📝 测试提示词: %s", prompt)

	result, err := client.GenerateContentSimple(prompt)
	if err != nil {
		log.Printf("❌ 简单请求失败: %v", err)
	} else {
		log.Printf("✅ 简单请求成功")
		log.Printf("📄 响应内容: %s", result)
	}
}
