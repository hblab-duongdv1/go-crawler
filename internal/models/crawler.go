package models

// CrawlResult holds the result of a crawl

type CrawlResult struct {
	Title string `json:"title"`

	Content string `json:"content"`

	Description string `json:"description"`

	Image string `json:"image"`

	Links []string `json:"links"`

	Keywords []string `json:"keywords"`

	Author string `json:"author"`

	Date string `json:"date"`

	Language string `json:"language"`

	Robots string `json:"robots"`

	Sitemap string `json:"sitemap"`
}
