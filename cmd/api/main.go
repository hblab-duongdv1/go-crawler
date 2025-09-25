// @title Go Crawler API
// @version 1.0
// @description A web crawler service that can crawl websites and summarize content using Google's Gemini AI
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /
// @schemes http https

package main

import (
	"log"

	"go-crawler/docs"
	"go-crawler/internal/controllers"
	"go-crawler/internal/services"
	"go-crawler/pkg/config"
	"go-crawler/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
	// Load environment variables
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// Initialize logger
	logger.InitLogger()

	// Initialize config
	cfg := config.LoadConfig()

	// Initialize Swagger docs
	docs.SwaggerInfo.Title = "Go Crawler API"
	docs.SwaggerInfo.Description = "A web crawler service that can crawl websites and summarize content using Google's Gemini AI"
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Host = "localhost:8080"
	docs.SwaggerInfo.BasePath = "/"
	docs.SwaggerInfo.Schemes = []string{"http", "https"}

	// Initialize services
	crawlerService := services.NewCrawlerService()
	geminiService, err := services.NewGeminiService()
	if err != nil {
		log.Fatal("Failed to create Gemini service: ", err)
	}

	// Initialize controllers
	crawlerController := controllers.NewCrawlerController(crawlerService, geminiService)

	// Initialize Gin router
	r := gin.Default()

	// Setup routes
	r.POST("/crawl", crawlerController.Crawl)
	r.POST("/summarize", crawlerController.Summarize)

	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.DisablingWrapHandler(swaggerFiles.Handler, "SWAGGER_DISABLE"))

	// Start server
	log.Printf("Server starting on port %s", cfg.Port)
	log.Fatal(r.Run(":" + cfg.Port))
}
