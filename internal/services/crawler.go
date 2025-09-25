package services

import (
	"fmt"
	"net/url"
	"strings"

	"go-crawler/internal/models"

	"github.com/gocolly/colly/v2"
)

// CrawlerService is an interface for the crawler service

type CrawlerService interface {
	Crawl(url string) (*models.CrawlResult, error)
}

// crawlerService is the implementation of the CrawlerService

type crawlerService struct{}

// NewCrawlerService creates a new CrawlerService

func NewCrawlerService() CrawlerService {

	return &crawlerService{}

}

// Crawl crawls a website and returns the title, content, and links

func (s *crawlerService) Crawl(inputURL string) (*models.CrawlResult, error) {

	result := &models.CrawlResult{}

	// Parse the URL to extract the domain
	parsedURL, err := url.Parse(inputURL)
	if err != nil {
		// If parsing fails, try adding http:// prefix
		parsedURL, err = url.Parse("http://" + inputURL)
		if err != nil {
			return nil, fmt.Errorf("invalid URL format: %s", inputURL)
		}
	}

	// Extract domain from the parsed URL
	domain := parsedURL.Host
	if domain == "" {
		return nil, fmt.Errorf("could not extract domain from URL: %s", inputURL)
	}

	c := colly.NewCollector(
		colly.AllowedDomains(domain),
	)

	c.OnHTML("title", func(e *colly.HTMLElement) {

		result.Title = e.Text

	})

	c.OnHTML("body", func(e *colly.HTMLElement) {
		// Extract text content and clean it up
		content := e.Text
		// Remove excessive whitespace and normalize
		content = strings.TrimSpace(content)
		result.Content = content
	})

	c.OnHTML("a[href]", func(e *colly.HTMLElement) {

		link := e.Request.AbsoluteURL(e.Attr("href"))

		if link != "" {

			result.Links = append(result.Links, link)

		}

	})

	c.OnRequest(func(r *colly.Request) {

		fmt.Println("Visiting", r.URL.String())

	})

	// Use the parsed URL for visiting, ensuring it has a scheme
	visitURL := parsedURL.String()
	if parsedURL.Scheme == "" {
		visitURL = "http://" + parsedURL.Host + parsedURL.Path
		if parsedURL.RawQuery != "" {
			visitURL += "?" + parsedURL.RawQuery
		}
	}

	err = c.Visit(visitURL)
	if err != nil {
		return nil, fmt.Errorf("failed to visit URL %s: %v", visitURL, err)
	}

	return result, nil

}
