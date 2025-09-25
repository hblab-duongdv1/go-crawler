package main

import (
	"log"

	"go-crawler/internal/controllers"
	"go-crawler/internal/services"
	"go-crawler/pkg/config"
	"go-crawler/pkg/logger"

	"github.com/gin-gonic/gin"
)

func main() {
	logger.InitLogger()

	cfg := config.LoadConfig()

	crawlerService := services.NewCrawlerService()
	geminiService, err := services.NewGeminiService()
	if err != nil {
		log.Fatal("Failed to create Gemini service: ", err)
	}

	crawlerController := controllers.NewCrawlerController(crawlerService, geminiService)

	r := gin.Default()

	r.POST("/crawl", crawlerController.Crawl)
	r.POST("/summarize", crawlerController.Summarize)

	log.Fatal(r.Run(":" + cfg.Port))
}
