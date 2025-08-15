package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"go-gin-example/models"
	"go-gin-example/pkg/gredis"
	"go-gin-example/pkg/logging"
	"go-gin-example/pkg/setting"
	"go-gin-example/pkg/util"
	"go-gin-example/routers"
)

func init() {
	setting.Setup()
	models.Setup()
	logging.Setup()
	gredis.Setup()
	util.Setup()

	// 初始化数据库表
	initDatabaseTables()
}

// initDatabaseTables 初始化数据库表
func initDatabaseTables() {
	log.Printf("🔧 开始初始化数据库表...")

	// 自动创建足球比赛表
	if err := models.GetDB().AutoMigrate(&models.FootballMatch{}).Error; err != nil {
		log.Printf("❌ 创建足球比赛表失败: %v", err)
	} else {
		log.Printf("✅ 足球比赛表初始化成功")
	}

	// 自动创建旅行会话表
	if err := models.GetDB().AutoMigrate(&models.TravelSession{}).Error; err != nil {
		log.Printf("❌ 创建旅行会话表失败: %v", err)
	} else {
		log.Printf("✅ 旅行会话表初始化成功")
	}

	// 自动创建旅行问题模板表
	if err := models.GetDB().AutoMigrate(&models.TravelQuestionTemplate{}).Error; err != nil {
		log.Printf("❌ 创建旅行问题模板表失败: %v", err)
	} else {
		log.Printf("✅ 旅行问题模板表初始化成功")
	}

	// 自动创建旅行计划缓存表
	if err := models.GetDB().AutoMigrate(&models.TravelPlanCache{}).Error; err != nil {
		log.Printf("❌ 创建旅行计划缓存表失败: %v", err)
	} else {
		log.Printf("✅ 旅行计划缓存表初始化成功")
	}

	// 自动创建旅行研究表
	if err := models.GetDB().AutoMigrate(&models.TravelResearch{}).Error; err != nil {
		log.Printf("❌ 创建旅行研究表失败: %v", err)
	} else {
		log.Printf("✅ 旅行研究表初始化成功")
	}

	// 自动创建旅行报告表
	if err := models.GetDB().AutoMigrate(&models.TravelReport{}).Error; err != nil {
		log.Printf("❌ 创建旅行报告表失败: %v", err)
	} else {
		log.Printf("✅ 旅行报告表初始化成功")
	}

	// 自动创建深度旅行计划表
	if err := models.GetDB().AutoMigrate(&models.DeepTravelPlan{}).Error; err != nil {
		log.Printf("❌ 创建深度旅行计划表失败: %v", err)
	} else {
		log.Printf("✅ 深度旅行计划表初始化成功")
	}

	// 自动创建深度旅行交互表
	if err := models.GetDB().AutoMigrate(&models.DeepTravelInteraction{}).Error; err != nil {
		log.Printf("❌ 创建深度旅行交互表失败: %v", err)
	} else {
		log.Printf("✅ 深度旅行交互表初始化成功")
	}

	log.Printf("✅ 数据库表初始化完成")
}

// @title Golang Gin API
// @version 1.0
// @description An example of gin
// @termsOfService https://go-gin-example
// @license.name MIT
// @license.url https://go-gin-example/blob/master/LICENSE
func main() {
	gin.SetMode(setting.ServerSetting.RunMode)

	routersInit := routers.InitRouter()
	readTimeout := setting.ServerSetting.ReadTimeout
	writeTimeout := setting.ServerSetting.WriteTimeout
	endPoint := fmt.Sprintf(":%d", setting.ServerSetting.HttpPort)
	maxHeaderBytes := 1 << 20

	server := &http.Server{
		Addr:           endPoint,
		Handler:        routersInit,
		ReadTimeout:    readTimeout,
		WriteTimeout:   writeTimeout,
		MaxHeaderBytes: maxHeaderBytes,
	}

	log.Printf("[info] start http server listening %s", endPoint)

	server.ListenAndServe()

	// If you want Graceful Restart, you need a Unix system and download github.com/fvbock/endless
	//endless.DefaultReadTimeOut = readTimeout
	//endless.DefaultWriteTimeOut = writeTimeout
	//endless.DefaultMaxHeaderBytes = maxHeaderBytes
	//server := endless.NewServer(endPoint, routersInit)
	//server.BeforeBegin = func(add string) {
	//	log.Printf("Actual pid is %d", syscall.Getpid())
	//}
	//
	//err := server.ListenAndServe()
	//if err != nil {
	//	log.Printf("Server err: %v", err)
	//}
}
