package controllers

import (
	"net/http"

	"go-crawler/internal/services"

	"github.com/gin-gonic/gin"
)

// CrawlerController holds the crawler and gemini services

type CrawlerController struct {
	CrawlerService services.CrawlerService

	GeminiService services.GeminiService
}

// NewCrawlerController creates a new CrawlerController

func NewCrawlerController(crawlerService services.CrawlerService, geminiService services.GeminiService) *CrawlerController {

	return &CrawlerController{

		CrawlerService: crawlerService,

		GeminiService: geminiService,
	}

}

// Crawl crawls a website and returns the title, content, and links
// @Summary Crawl a website
// @Description Crawl a website and extract title, content, and links
// @Tags crawl
// @Accept json
// @Produce json
// @Param request body models.CrawlRequest true "Crawl request"
// @Success 200 {object} models.CrawlResult "Successfully crawled website"
// @Failure 400 {object} models.ErrorResponse "Bad request"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /crawl [post]
func (cc *CrawlerController) Crawl(c *gin.Context) {

	var json struct {
		URL string `json:"url"`
	}

	if err := c.ShouldBindJSON(&json); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

		return

	}

	result, err := cc.CrawlerService.Crawl(json.URL)

	if err != nil {
		// Check if it's a domain/URL validation error
		if err.Error() == "invalid URL format" || err.Error() == "could not extract domain from URL" {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, result)

}

// Summarize crawls a website and returns a summary of the content
// @Summary Summarize website content
// @Description Crawl a website and generate an AI summary of its content using Gemini
// @Tags summarize
// @Accept json
// @Produce json
// @Param request body models.CrawlRequest true "Summarize request"
// @Success 200 {object} models.SummarizeResponse "Successfully summarized website"
// @Failure 400 {object} models.ErrorResponse "Bad request"
// @Failure 500 {object} models.ErrorResponse "Internal server error"
// @Router /summarize [post]
func (cc *CrawlerController) Summarize(c *gin.Context) {

	var json struct {
		URL string `json:"url"`
	}

	if err := c.ShouldBindJSON(&json); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

		return

	}

	crawlResult, err := cc.CrawlerService.Crawl(json.URL)

	if err != nil {
		// Check if it's a domain/URL validation error
		if err.Error() == "invalid URL format" || err.Error() == "could not extract domain from URL" {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		}
		return
	}

	summary, err := cc.GeminiService.Summarize(crawlResult.Title + " " + crawlResult.Content)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})

		return

	}

	c.JSON(http.StatusOK, gin.H{"summary": summary})

}
