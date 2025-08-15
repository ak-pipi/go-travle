package routers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	_ "go-gin-example/docs"

	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/swaggo/gin-swagger/swaggerFiles"

	"go-gin-example/middleware/jwt"
	"go-gin-example/pkg/export"
	"go-gin-example/pkg/qrcode"
	"go-gin-example/pkg/upload"
	"go-gin-example/routers/api"
	v1 "go-gin-example/routers/api/v1"
	v2 "go-gin-example/routers/api/v2"
)

// InitRouter initialize routing information
func InitRouter() *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	r.StaticFS("/export", http.Dir(export.GetExcelFullPath()))
	r.StaticFS("/upload/images", http.Dir(upload.GetImageFullPath()))
	r.StaticFS("/qrcode", http.Dir(qrcode.GetQrCodeFullPath()))

	r.POST("/auth", api.GetAuth)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	r.POST("/upload", api.UploadImage)

	// 比赛预测接口（不需要认证）
	r.POST("/api/v1/match-prediction", v1.PredictMatch)

	// 足球比赛数据接口（不需要认证）
	r.GET("/api/v1/football-matches", v1.GetFootballMatches)
	r.GET("/api/v1/football-matches/upcoming", v1.GetUpcomingMatches)
	r.GET("/api/v1/football-matches/detail/:id", v1.GetFootballMatchByID)
	r.GET("/api/v1/football-matches/betting", v1.GetBettingMatches)

	// AI旅行计划接口（不需要认证）
	r.POST("/api/v1/travel/init-requirements", v1.InitTravelRequirements)
	r.POST("/api/v1/travel/summarize-requirements", v1.SummarizeTravelRequirements)
	r.POST("/api/v1/travel/start-planning", v1.StartTravelPlanning)

	// AI深度研究接口（不需要认证）
	r.POST("/api/v1/research/start", v1.StartTravelResearch)
	r.GET("/api/v1/research/task/:task_id/progress", v1.GetResearchProgress)
	r.GET("/api/v1/research/task/:task_id/result", v1.GetResearchResult)
	r.POST("/api/v1/research/generate-report", v1.GenerateTravelReport)
	r.GET("/api/v1/research/report/:report_id", v1.GetTravelReport)
	r.GET("/api/v1/research/session/:session_id/status", v1.GetSessionResearchStatus)

	// 演示接口（不需要认证）
	r.POST("/api/v1/demo/create-session", v1.CreateDemoTravelSession)
	r.POST("/api/v1/demo/deep-travel-workflow", v1.DemoDeepTravelWorkflow)
	r.POST("/api/v1/demo/requirements-summary", v1.DemoRequirementsSummary)

	r.GET("/api/v1/demo/research-summary", v1.DemoResearchSummary)
	r.GET("/api/v1/demo/research-progress", v1.DemoResearchProgress)

	// 模板系统演示接口
	r.GET("/api/v1/templates", v1.GetAvailableTemplates)
	r.GET("/api/v1/templates/category/:category", v1.GetTemplatesByCategory)
	r.POST("/api/v1/templates/select", v1.DemoTemplateSelection)
	r.POST("/api/v1/templates/json-report", v1.DemoJSONReport)

	// AI深度定制旅行计划接口（不需要认证）
	r.POST("/api/v1/deep-travel/init", v1.InitDeepTravelPlan)
	r.POST("/api/v1/deep-travel/interact", v1.ProcessDeepTravelInteraction)
	r.POST("/api/v1/deep-travel/research", v1.StartDeepTravelResearch)
	r.POST("/api/v1/deep-travel/report", v1.GenerateDeepTravelReport)

	// 报告相关接口 - 使用不同的路径避免冲突
	r.GET("/api/v1/deep-travel/reports/:report_id", v1.GetDeepTravelReport)

	// 计划相关接口 - 使用plan前缀避免冲突
	r.GET("/api/v1/deep-travel/plan/:plan_id/status", v1.GetDeepTravelPlanStatus)
	r.GET("/api/v1/deep-travel/plan/:plan_id/reports", v1.GetDeepTravelReports)
	r.GET("/api/v1/deep-travel/plan/:plan_id/thinking", v1.GetResearchThinkingProcess)
	r.GET("/api/v1/deep-travel/plan/:plan_id", v1.GetDeepTravelPlan)

	// Tavily增强研究接口（不影响原有research接口）
	r.POST("/api/v1/tavily-research", v1.TavilyResearchHandler)

	// V2 API - MCP多智能体版本
	r.GET("/api/v2/test", v2.TestHandler)
	r.POST("/api/v2/tavily-research", v2.TavilyResearchHandler)

	apiv1 := r.Group("/api/v1")
	apiv1.Use(jwt.JWT())
	{
		//获取标签列表
		apiv1.GET("/tags", v1.GetTags)
		//新建标签
		apiv1.POST("/tags", v1.AddTag)
		//更新指定标签
		apiv1.PUT("/tags/:id", v1.EditTag)
		//删除指定标签
		apiv1.DELETE("/tags/:id", v1.DeleteTag)
		//导出标签
		r.POST("/tags/export", v1.ExportTag)
		//导入标签
		r.POST("/tags/import", v1.ImportTag)

		//获取文章列表
		apiv1.GET("/articles", v1.GetArticles)
		//获取指定文章
		apiv1.GET("/articles/:id", v1.GetArticle)
		//新建文章
		apiv1.POST("/articles", v1.AddArticle)
		//更新指定文章
		apiv1.PUT("/articles/:id", v1.EditArticle)
		//删除指定文章
		apiv1.DELETE("/articles/:id", v1.DeleteArticle)
		//生成文章海报
		apiv1.POST("/articles/poster/generate", v1.GenerateArticlePoster)
	}

	return r
}
