package service

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"go-gin-example/models"
)

// DataParserService 数据解析服务
type DataParserService struct{}

// NewDataParserService 创建数据解析服务
func NewDataParserService() *DataParserService {
	return &DataParserService{}
}

// MarshalToJSON 将数据序列化为JSON字符串
func (dps *DataParserService) MarshalToJSON(data interface{}) string {
	bytes, _ := json.Marshal(data)
	return string(bytes)
}

// ParseJSONToSlice 解析JSON字符串为交互响应切片
func (dps *DataParserService) ParseJSONToSlice(jsonStr string) []models.InteractionResponse {
	var responses []models.InteractionResponse
	json.Unmarshal([]byte(jsonStr), &responses)
	return responses
}

// ParseJSONFromResponse 从AI响应中解析JSON数据
func (dps *DataParserService) ParseJSONFromResponse(response string) map[string]interface{} {
	// 查找JSON代码块
	start := strings.Index(response, "```json")
	if start == -1 {
		return nil
	}
	start += 7 // 跳过```json

	end := strings.Index(response[start:], "```")
	if end == -1 {
		return nil
	}

	jsonStr := strings.TrimSpace(response[start : start+end])

	var result map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		log.Printf("⚠️ JSON解析失败: %v", err)
		return nil
	}

	return result
}

// ParseAIThinkingProcess 解析AI返回的思考过程
func (dps *DataParserService) ParseAIThinkingProcess(aiResponse, stageName string) (map[string]interface{}, error) {
	// 查找JSON代码块
	start := strings.Index(aiResponse, "{")
	if start == -1 {
		return nil, fmt.Errorf("未找到JSON格式数据")
	}

	// 查找最后一个}
	end := strings.LastIndex(aiResponse, "}")
	if end == -1 {
		return nil, fmt.Errorf("JSON格式不完整")
	}

	jsonStr := aiResponse[start : end+1]

	var result map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil, fmt.Errorf("JSON解析失败: %v", err)
	}

	// 确保包含必要字段
	if result["stage_name"] == nil {
		result["stage_name"] = stageName
	}
	if result["icon"] == nil {
		result["icon"] = dps.getStageIcon(stageName)
	}

	// 添加元数据
	result["timestamp"] = time.Now().Format("2006-01-02 15:04:05")
	result["data_source"] = "AI思考过程"

	return result, nil
}

// ParseAIGeneratedQuestions 解析AI生成的问题
func (dps *DataParserService) ParseAIGeneratedQuestions(aiResponse string) ([]models.InteractionQuestion, error) {
	// 清理AI响应
	cleanResponse := strings.TrimSpace(aiResponse)
	if strings.HasPrefix(cleanResponse, "```json") {
		cleanResponse = strings.TrimPrefix(cleanResponse, "```json")
		cleanResponse = strings.TrimSuffix(cleanResponse, "```")
		cleanResponse = strings.TrimSpace(cleanResponse)
	}

	// 解析JSON
	var response struct {
		Questions []models.InteractionQuestion `json:"questions"`
	}

	if err := json.Unmarshal([]byte(cleanResponse), &response); err != nil {
		return nil, fmt.Errorf("解析AI生成的问题JSON失败: %v", err)
	}

	// 验证和补充问题数据
	for i := range response.Questions {
		question := &response.Questions[i]

		// 确保必要字段
		if question.ID == "" {
			question.ID = fmt.Sprintf("ai_question_%d", i+1)
		}
		if question.Type == "" {
			question.Type = "single_choice"
		}
		if question.Category == "" {
			question.Category = "general"
		}
		if question.Priority == 0 {
			question.Priority = i + 1
		}
	}

	return response.Questions, nil
}

// ParseAIRequirementsResponse 解析AI生成的需求响应
func (dps *DataParserService) ParseAIRequirementsResponse(response string) (map[string]interface{}, error) {
	// 清理并解析JSON
	cleanResult := strings.TrimSpace(response)
	if strings.HasPrefix(cleanResult, "```json") {
		cleanResult = strings.TrimPrefix(cleanResult, "```json")
		cleanResult = strings.TrimSuffix(cleanResult, "```")
		cleanResult = strings.TrimSpace(cleanResult)
	}

	var aiRequirements map[string]interface{}
	if err := json.Unmarshal([]byte(cleanResult), &aiRequirements); err != nil {
		return nil, fmt.Errorf("JSON解析失败: %v", err)
	}

	return aiRequirements, nil
}

// ParseDeepSeekResearchResponse 解析DeepSeek AI的研究响应
func (dps *DataParserService) ParseDeepSeekResearchResponse(aiResponse, apiType string) (map[string]interface{}, error) {
	// 尝试从AI响应中提取JSON
	jsonStart := strings.Index(aiResponse, "{")
	jsonEnd := strings.LastIndex(aiResponse, "}")

	if jsonStart == -1 || jsonEnd == -1 || jsonEnd <= jsonStart {
		return nil, fmt.Errorf("无法在AI响应中找到有效的JSON")
	}

	jsonStr := aiResponse[jsonStart : jsonEnd+1]

	// 解析JSON
	var result map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil, fmt.Errorf("JSON解析失败: %v", err)
	}

	// 验证必要字段
	if _, ok := result["summary"]; !ok {
		return nil, fmt.Errorf("响应中缺少summary字段")
	}

	if _, ok := result["data_count"]; !ok {
		return nil, fmt.Errorf("响应中缺少data_count字段")
	}

	// 根据API类型验证特定字段
	switch apiType {
	case "attractions":
		if _, ok := result["attractions"]; !ok {
			return nil, fmt.Errorf("景点数据中缺少attractions字段")
		}
	case "accommodation":
		if _, ok := result["hotels"]; !ok {
			return nil, fmt.Errorf("住宿数据中缺少hotels字段")
		}
	case "dining":
		if _, ok := result["restaurants"]; !ok {
			return nil, fmt.Errorf("餐饮数据中缺少restaurants字段")
		}
	case "transport":
		if _, ok := result["transport"]; !ok {
			return nil, fmt.Errorf("交通数据中缺少transport字段")
		}
	}

	return result, nil
}

// ExtractDestination 提取目的地
func (dps *DataParserService) ExtractDestination(userInput string) string {
	// 简单的目的地提取逻辑
	keywords := []string{"去", "到", "旅游", "旅行"}
	for _, keyword := range keywords {
		if idx := strings.Index(userInput, keyword); idx != -1 {
			// 提取关键词后的部分作为目的地
			remaining := userInput[idx+len(keyword):]
			if len(remaining) > 0 {
				words := strings.Fields(remaining)
				if len(words) > 0 {
					// 清理目的地名称，去掉"旅游"等后缀
					destination := words[0]
					if strings.HasSuffix(destination, "旅游") {
						destination = strings.TrimSuffix(destination, "旅游")
					}
					return destination
				}
			}
		}
	}
	return "未指定"
}

// ExtractDuration 提取旅行时长
func (dps *DataParserService) ExtractDuration(userInput string) string {
	keywords := []string{"天", "日", "周", "星期"}
	for _, keyword := range keywords {
		if strings.Contains(userInput, keyword) {
			// 查找数字+关键词的组合
			for i := 0; i < len(userInput)-len(keyword); i++ {
				if userInput[i:i+len(keyword)] == keyword && i > 0 {
					// 往前查找数字
					for j := i - 1; j >= 0; j-- {
						if userInput[j] >= '0' && userInput[j] <= '9' {
							return userInput[j : i+len(keyword)]
						}
					}
				}
			}
		}
	}
	return "未指定"
}

// ExtractTravelers 提取出行人数
func (dps *DataParserService) ExtractTravelers(userInput string) string {
	if strings.Contains(userInput, "家庭") || strings.Contains(userInput, "亲子") || strings.Contains(userInput, "家人") {
		return "家庭"
	}
	if strings.Contains(userInput, "情侣") || strings.Contains(userInput, "两人") {
		return "情侣"
	}
	if strings.Contains(userInput, "朋友") || strings.Contains(userInput, "同学") {
		return "朋友"
	}
	if strings.Contains(userInput, "独自") || strings.Contains(userInput, "一个人") {
		return "独自"
	}
	return "未指定"
}

// ExtractBudgetInfo 提取预算信息
func (dps *DataParserService) ExtractBudgetInfo(requirements string) map[string]interface{} {
	if !strings.Contains(requirements, "预算") && !strings.Contains(requirements, "元") {
		return nil
	}

	budget := map[string]interface{}{
		"total": "待确定",
		"breakdown": map[string]string{
			"住宿": "30%",
			"餐饮": "25%",
			"交通": "25%",
			"景点": "15%",
			"其他": "5%",
		},
	}

	// 简单的预算提取逻辑
	if strings.Contains(requirements, "元") {
		budget["total"] = "已指定"
	}

	return budget
}

// ExtractBudgetFromRequirements 从需求中提取预算信息
func (dps *DataParserService) ExtractBudgetFromRequirements(requirements string) string {
	// 简单的预算提取逻辑
	if strings.Contains(requirements, "预算") {
		return requirements
	}
	return ""
}

// GetStageIcon 获取阶段图标
func (dps *DataParserService) GetStageIcon(stageName string) string {
	icons := map[string]string{
		"目的地分析": "🌍",
		"景点调研":  "🏛️",
		"住宿研究":  "🏨",
		"餐饮探索":  "🍽️",
		"交通规划":  "🚗",
		"AI分析":  "🤖",
		"数据整理":  "📊",
	}
	if icon, exists := icons[stageName]; exists {
		return icon
	}
	return "📋"
}

// getStageIcon 内部方法获取阶段图标
func (dps *DataParserService) getStageIcon(stageName string) string {
	return dps.GetStageIcon(stageName)
}
