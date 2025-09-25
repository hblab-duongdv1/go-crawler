# Go Crawler

A web crawler service built with Go that can crawl websites and summarize content using Google's Gemini AI.

## Features

- 🌐 **Web Crawling**: Extract title, description, and links from websites
- 🤖 **AI Summarization**: Summarize crawled content using Google Gemini AI
- 🚀 **REST API**: Clean REST endpoints for crawling and summarization
- 📖 **Swagger Documentation**: Interactive API documentation with Swagger UI
- 📦 **Clean Architecture**: Well-structured Go project following best practices

## Project Structure

```
go-crawler/
├── cmd/                    # Application entry points
│   ├── api/main.go        # API server with Swagger UI
│   └── server/main.go     # Main server
├── docs/                  # Swagger documentation
│   ├── docs.go           # Generated Swagger docs
│   ├── swagger.json      # Swagger JSON spec
│   └── swagger.yaml      # Swagger YAML spec
├── internal/              # Private application code
│   ├── controllers/       # HTTP handlers
│   ├── models/           # Data models
│   ├── repositories/     # Data access layer
│   └── services/        # Business logic
├── pkg/                  # Public packages
│   ├── config/          # Configuration management
│   └── logger/          # Logging utilities
├── main.go              # Root entry point
├── go.mod               # Go module definition
└── README.md            # This file
```

## Prerequisites

- Go 1.23.0 or higher
- Google Gemini API key (for summarization feature)

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd go-crawler
```

2. Install dependencies:
```bash
go mod download
```

3. Set up environment variables:
```bash
# Create .env file
echo "GEMINI_API_KEY=your_gemini_api_key_here" > .env
echo "PORT=8080" >> .env
```

## Usage

### Running the Application

You can run the application in several ways:

1. **Using the main entry point:**
```bash
go run main.go
```

2. **Using the API server:**
```bash
go run cmd/api/main.go
```

3. **Using the server:**
```bash
go run cmd/server/main.go
```

4. **Using Docker: **
```bash
docker-compose up
```

The server will start on port 8080 by default (configurable via PORT environment variable).

### Swagger Documentation

The API includes interactive Swagger documentation that you can access at:

```
http://localhost:8080/swagger/index.html
```

The Swagger UI provides:
- 📖 **Interactive API Documentation**: Browse all endpoints with detailed descriptions
- 🧪 **Try It Out**: Test API endpoints directly from the browser
- 📋 **Request/Response Examples**: See example payloads and responses
- 🔍 **Model Definitions**: View data structures and schemas

### API Endpoints

#### 1. Crawl Website
**POST** `/crawl`

Crawl a website and extract title, description, and links.

**Request Body:**
```json
{
  "url": "example.com"
}
```

**Response:**
```json
{
  "title": "Example Website",
  "description": "This is an example website",
  "links": [
    "https://example.com/page1",
    "https://example.com/page2"
  ]
}
```

#### 2. Summarize Website
**POST** `/summarize`

Crawl a website and generate an AI summary of its content.

**Request Body:**
```json
{
  "url": "example.com"
}
```

**Response:**
```json
{
  "summary": "This website is about..."
}
```

### Example Usage

#### Using curl:
```bash
# Crawl a website
curl -X POST http://localhost:8080/crawl \
  -H "Content-Type: application/json" \
  -d '{"url": "example.com"}'

# Summarize a website
curl -X POST http://localhost:8080/summarize \
  -H "Content-Type: application/json" \
  -d '{"url": "example.com"}'
```

#### Using Swagger UI:
1. Start the server: `go run cmd/api/main.go`
2. Open browser: `http://localhost:8080/swagger/index.html`
3. Click on any endpoint to expand it
4. Click "Try it out" button
5. Enter your request data and click "Execute"

## Configuration

The application uses environment variables for configuration:

- `GEMINI_API_KEY`: Required for AI summarization feature
- `PORT`: Server port (default: 8080)

## Development

### Building

```bash
# Build all packages
go build ./...

# Build specific binary
go build -o bin/crawler cmd/api/main.go
```

### Testing

```bash
# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...
```

### Swagger Documentation Generation

```bash
# Generate/update Swagger documentation
~/go/bin/swag init -g cmd/api/main.go -o docs

# Or if swag is in your PATH
swag init -g cmd/api/main.go -o docs
```

**Note**: Regenerate docs whenever you modify API endpoints or models.

## Dependencies

- [Gin](https://github.com/gin-gonic/gin) - HTTP web framework
- [Colly](https://github.com/gocolly/colly) - Web scraping framework
- [Google Gemini AI](https://github.com/google/generative-ai-go) - AI summarization
- [Godotenv](https://github.com/joho/godotenv) - Environment variable loading
- [Swagger](https://github.com/swaggo/swag) - API documentation generation
- [Gin-Swagger](https://github.com/swaggo/gin-swagger) - Swagger UI integration for Gin

## License

This project is licensed under the MIT License.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## Support

If you encounter any issues or have questions, please open an issue on the GitHub repository.