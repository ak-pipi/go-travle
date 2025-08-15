package prompts

import "fmt"

// DeepTravelPrompts 深度旅行服务Prompt词集合
type DeepTravelPrompts struct{}

// NewDeepTravelPrompts 创建深度旅行Prompt词实例
func NewDeepTravelPrompts() *DeepTravelPrompts {
	return &DeepTravelPrompts{}
}

// GetRequirementsExtractionPrompt 获取需求提取Prompt
func (dp *DeepTravelPrompts) GetRequirementsExtractionPrompt(userInput string) string {
	return `请分析以下用户的旅行需求，提取关键信息并以JSON格式返回：

用户需求：` + userInput + `

请提取以下信息：
- destination: 目的地（城市/地区）
- duration: 旅行天数
- budget: 预算范围
- travel_type: 旅行类型（休闲/商务/探险/文化/美食等）
- travel_style: 旅行风格（舒适/经济/奢华/背包客等）
- group_type: 出行人群（独自/情侣/家庭/朋友/商务等）
- interests: 兴趣偏好数组
- special_requirements: 特殊需求
- departure_location: 出发地（如果提到）
- travel_dates: 具体日期（如果提到）

返回标准JSON格式，如果信息不明确请标注"待确定"。
请严格按照JSON格式返回，不要包含任何其他文字说明。`
}

// GetInteractionQuestionsPrompt 获取交互问题生成Prompt
func (dp *DeepTravelPrompts) GetInteractionQuestionsPrompt(requirements map[string]interface{}, level string) string {
	destination, _ := requirements["destination"].(string)
	duration, _ := requirements["duration"].(string)
	budget, _ := requirements["budget"].(string)
	groupType, _ := requirements["group_type"].(string)
	interests, _ := requirements["interests"].([]string)

	return `请根据用户的初始旅行需求，生成个性化的深度交互问题，用于进一步了解用户的具体偏好和需求。

## 用户初始需求分析：
- 目的地: ` + destination + `
- 行程时长: ` + duration + `
- 预算范围: ` + budget + `
- 出行类型: ` + groupType + `
- 兴趣偏好: ` + fmt.Sprintf("%v", interests) + `

## 个性化级别: ` + level + `
- basic: 生成3-4个核心问题
- detailed: 生成5-6个详细问题  
- comprehensive: 生成7-8个全面问题

## 问题生成要求：

1. **个性化针对性**：基于用户的目的地和兴趣生成针对性问题
2. **深度挖掘**：挖掘用户未明确表达的潜在需求和偏好
3. **实用性**：问题答案能直接指导行程规划和推荐
4. **多样化**：涵盖住宿、餐饮、活动、交通、文化体验等维度

## 输出格式（严格按照JSON格式）：
{
  "questions": [
    {
      "question": "问题内容",
      "type": "single_choice|multiple_choice|text_input|range_slider",
      "description": "问题说明",
      "category": "accommodation|dining|activities|transport|culture|budget|special",
      "priority": 1,
      "required": true,
      "options": ["选项1", "选项2", "选项3"]
    }
  ]
}

注意：请确保问题内容清晰且与用户需求相关。
请直接返回JSON格式，不要包含其他文字说明：`
}

// GetAIInsightsPrompt 获取AI洞察生成Prompt
func (dp *DeepTravelPrompts) GetAIInsightsPrompt(userInput string, requirements map[string]interface{}) string {
	return `基于用户的旅行需求，生成简洁的AI洞察分析：

用户需求：` + userInput + `
提取信息：` + fmt.Sprintf("%v", requirements) + `

请生成1-2句话的洞察，包含：
1. 对用户旅行偏好的理解
2. 一个个性化建议或亮点推荐

保持简洁、友好、有用的语调。`
}

// GetRequirementsSummaryPrompt 获取需求总结Prompt
func (dp *DeepTravelPrompts) GetRequirementsSummaryPrompt(baseRequirements map[string]interface{}, userResponses []map[string]interface{}) string {
	prompt := `请基于用户的初始需求和交互回答，生成一份专业、详细的旅行需求总结。这份总结将作为深度定制旅行计划的核心输入，用户可以修改。

## 用户初始需求分析：
`

	// 添加基础需求信息
	for key, value := range baseRequirements {
		if value != nil && value != "待确定" {
			prompt += fmt.Sprintf("- %s: %v\n", key, value)
		}
	}

	prompt += "\n## 用户交互回答：\n"

	// 添加用户交互回答
	for _, response := range userResponses {
		if questionID, ok := response["question_id"].(string); ok {
			if answer, ok := response["answer"]; ok {
				// 尝试获取问题文本，如果有的话
				questionText := questionID
				if qText, exists := response["question_text"].(string); exists && qText != "" {
					questionText = qText
				}
				prompt += fmt.Sprintf("问题: %s\n", questionText)
				prompt += fmt.Sprintf("回答: %v\n\n", answer)
			}
		}
	}

	prompt += `
## 请生成需求总结，严格要求：

1. 输出格式：纯文本格式，严禁使用任何markdown标记（**、#、-、*等）、加粗符号、标题符号
2. 字数限制：严格控制在800字以内，简洁明了
3. 内容结构：包含目的地、时间、预算、出行人群、兴趣偏好、住宿餐饮要求
4. 语言风格：自然流畅的中文段落描述，不要使用条目式列举或分点表述
5. 个性化体现：基于用户具体回答的个性化需求和偏好
6. 实用性：为后续深度研究提供明确可操作的指导

重要提醒：输出内容必须是连续的段落文本，不要使用任何符号、标记、编号或分层结构。直接以"根据您的需求..."开始描述。

请输出纯文本需求总结：`

	return prompt
}

// GetDeepSeekResearchPrompt 获取DeepSeek研究Prompt
func (dp *DeepTravelPrompts) GetDeepSeekResearchPrompt(taskType, destination, userInput string) string {
	basePrompt := `你是中国顶级的旅游研究专家，精通全国各地的旅游资源。请基于用户需求为目的地"` + destination + `"生成详细的研究数据。

用户需求：` + userInput + `

请生成以下格式的JSON数据：`

	switch taskType {
	case "attractions":
		return basePrompt + `
{
  "summary": "景点研究总结",
  "data_count": 景点数量,
  "attractions": [
    {
      "id": "景点ID",
      "name": "景点名称",
      "description": "详细描述",
      "address": "具体地址",
      "rating": 评分(4.0-5.0),
      "price": 门票价格,
      "images": ["图片URL1", "图片URL2"],
      "tags": ["标签1", "标签2"],
      "opening_hours": "开放时间",
      "best_time": "最佳游览时间",
      "tips": "实用建议"
    }
  ],
  "destination": "` + destination + `",
  "source": "DeepSeek AI研究"
}

请确保数据真实、详细、实用，包含至少3-5个主要景点。`

	case "accommodation":
		return basePrompt + `
{
  "summary": "住宿研究总结",
  "data_count": 酒店数量,
  "hotels": [
    {
      "id": "酒店ID",
      "name": "酒店名称",
      "address": "详细地址",
      "rating": 评分(4.0-5.0),
      "price": 每晚价格,
      "images": ["图片URL1", "图片URL2"],
      "amenities": ["设施1", "设施2"],
      "room_types": ["房型1", "房型2"],
      "reviews": 评价数量,
      "booking_url": "预订链接"
    }
  ],
  "destination": "` + destination + `",
  "budget": "预算范围",
  "check_in": "入住日期",
  "check_out": "退房日期",
  "source": "DeepSeek AI研究"
}

请确保数据真实、详细、实用，包含至少3-5家不同类型的住宿选择。`

	case "dining":
		return basePrompt + `
{
  "summary": "餐饮研究总结",
  "data_count": 餐厅数量,
  "restaurants": [
    {
      "id": "餐厅ID",
      "name": "餐厅名称",
      "address": "详细地址",
      "rating": 评分(4.0-5.0),
      "price": "人均价格",
      "cuisine": "菜系",
      "specialties": ["特色菜1", "特色菜2"],
      "images": ["图片URL1", "图片URL2"],
      "reviews": 评价数量,
      "phone": "联系电话"
    }
  ],
  "destination": "` + destination + `",
  "cuisine": "当地特色菜系",
  "source": "DeepSeek AI研究"
}

请确保数据真实、详细、实用，包含至少3-5家特色餐厅。`

	case "transport":
		return basePrompt + `
{
  "summary": "交通研究总结",
  "data_count": 交通方式数量,
  "transport": [
    {
      "type": "交通方式",
      "from": "出发地",
      "to": "目的地",
      "duration": "耗时",
      "price": 价格,
      "distance": 距离(公里),
      "description": "详细描述",
      "tips": "实用建议"
    }
  ],
  "from": "北京",
  "to": "` + destination + `",
  "source": "DeepSeek AI研究"
}

请确保数据真实、详细、实用，包含飞机、高铁、汽车等多种交通方式。`

	default:
		return basePrompt + `
{
  "summary": "研究总结",
  "data_count": 数据条数,
  "data": [
    {
      "name": "项目名称",
      "description": "详细描述",
      "value": "数值或信息"
    }
  ],
  "destination": "` + destination + `",
  "source": "DeepSeek AI研究"
}`
	}
}

// GetStageResearchPrompt 获取阶段研究Prompt
func (dp *DeepTravelPrompts) GetStageResearchPrompt(stageName, prompt, userInput, requirements string) string {
	return `你是一位专业的旅行规划师，现在正在进行"` + stageName + `"阶段的研究工作。

## 研究背景：
- 用户需求：` + userInput + `
- 提取的需求信息：` + requirements + `
- 研究阶段：` + stageName + `

## 研究任务：
` + prompt + `

## 输出要求：
请以JSON格式返回研究结果，包含以下字段：
- stage_name: 阶段名称
- icon: 阶段图标
- thinking_process: 思考过程
- research_data: 研究数据
- recommendations: 建议
- status: 完成状态

请确保返回的数据结构清晰，内容详实，能够为后续的旅行规划提供有价值的参考。`
}

// GetAIAnalysisPrompt 获取AI分析Prompt
func (dp *DeepTravelPrompts) GetAIAnalysisPrompt(userInput, requirements string) string {
	return `基于用户需求：` + userInput + `
提取信息：` + requirements + `

请进行深度分析并生成个性化建议，包括：
1. 行程安排建议
2. 预算分配建议
3. 特色体验推荐
4. 注意事项提醒

请以JSON格式返回分析结果。`
}

// GetReportGenerationPrompt 获取报告生成Prompt
func (dp *DeepTravelPrompts) GetReportGenerationPrompt(planData, researchData map[string]interface{}, templateStyle string) string {
	return `请基于以下信息生成一份专业的旅行报告：

## 旅行计划信息：
` + fmt.Sprintf("%v", planData) + `

## 研究数据：
` + fmt.Sprintf("%v", researchData) + `

## 报告风格：` + templateStyle + `

请生成一份结构清晰、内容详实的旅行报告，包含：
1. 行程概览
2. 详细行程安排
3. 住宿推荐
4. 餐饮建议
5. 交通方案
6. 预算分析
7. 注意事项
8. 个性化建议

请使用HTML格式输出，确保报告美观易读。`
}

// GetMockDataPrompt 获取模拟数据生成Prompt
func (dp *DeepTravelPrompts) GetMockDataPrompt(taskName, destination string) string {
	return `请为"` + taskName + `"任务生成模拟数据，目的地为"` + destination + `"。

请生成真实可信的模拟数据，包含：
- 数据摘要
- 数据条数
- 具体数据内容
- 数据来源标识
- 时间戳

请以JSON格式返回，确保数据结构完整。`
}

// GetErrorHandlingPrompt 获取错误处理Prompt
func (dp *DeepTravelPrompts) GetErrorHandlingPrompt(errorType, context string) string {
	return `在处理"` + context + `"时遇到了"` + errorType + `"错误。

请提供：
1. 错误原因分析
2. 解决方案建议
3. 备用处理方案
4. 用户友好的错误信息

请以JSON格式返回错误处理信息。`
}

// GetValidationPrompt 获取数据验证Prompt
func (dp *DeepTravelPrompts) GetValidationPrompt(dataType, data string) string {
	return `请验证以下` + dataType + `数据的完整性和准确性：

数据内容：` + data + `

请检查：
1. 数据格式是否正确
2. 必要字段是否完整
3. 数据内容是否合理
4. 是否需要补充或修正

请以JSON格式返回验证结果。`
}

// GetOptimizationPrompt 获取优化建议Prompt
func (dp *DeepTravelPrompts) GetOptimizationPrompt(planData map[string]interface{}) string {
	return `请对以下旅行计划进行优化分析：

计划数据：` + fmt.Sprintf("%v", planData) + `

请提供：
1. 时间安排优化建议
2. 预算分配优化建议
3. 路线规划优化建议
4. 体验提升建议
5. 风险规避建议

请以JSON格式返回优化建议。`
}
