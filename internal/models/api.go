package models

// CrawlRequest represents the request body for crawl endpoint
type CrawlRequest struct {
	URL string `json:"url" example:"example.com" binding:"required"`
}

// SummarizeResponse represents the response for summarize endpoint
type SummarizeResponse struct {
	Summary string `json:"summary" example:"This website is about example domain usage and provides information about how example domains work."`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error" example:"Invalid URL format"`
}
