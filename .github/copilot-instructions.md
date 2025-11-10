# Go Fiber Backend API Project

## Project Overview
This is a backend API project built with Go and the Fiber web framework. The project follows a clean architecture pattern with separate layers for configuration, routing, middleware, and handlers.

## Technology Stack
- **Language**: Go 1.21+
- **Web Framework**: Fiber v2
- **Environment Management**: godotenv
- **Architecture**: Modular structure with separate concerns

## Project Structure
```
├── main.go              # Application entry point
├── go.mod              # Go module file
├── go.sum              # Go dependencies checksum
├── .env                # Environment variables (not in git)
├── .env.example        # Environment variables template
├── .gitignore          # Git ignore file
├── README.md           # Project documentation
├── config/             # Configuration management
│   └── config.go       # App configuration and environment loading
├── handlers/           # Request handlers/controllers
├── middleware/         # Custom middleware functions
│   └── middleware.go   # Logger and CORS middleware
├── routes/             # Route definitions
│   └── routes.go       # API routes setup
└── public/             # Static files (if any)
```

## Development Environment Setup

### Prerequisites
- Go 1.21 or higher installed
- Make sure $GOPATH and $GOROOT are properly set

### Environment Setup
1. **Always copy `.env.example` to `.env`** before running the application
2. **Always run `go mod tidy`** after adding new dependencies
3. **Always run `go mod download`** to ensure all dependencies are available

### Build and Run Commands
```bash
# Install dependencies (run this first)
go mod tidy

# Run in development mode
go run main.go

# Build for production
go build -o app main.go

# Run built binary
./app

# Test the application
go test ./...

# Format code
go fmt ./...

# Vet code for issues
go vet ./...
```

### Environment Variables
The application uses the following environment variables (see `.env.example`):
- `PORT`: Server port (default: 3000)
- `APP_ENV`: Environment mode (development/production)
- `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`: Database configuration

## Code Conventions

### File Naming
- Use lowercase with underscores for file names: `user_handler.go`
- Package names should be lowercase, single word: `package handlers`

### Function and Variable Naming
- Use camelCase for private functions and variables: `getUserById`
- Use PascalCase for exported functions and variables: `GetUserById`
- Use descriptive names that clearly indicate purpose

### Error Handling
- Always handle errors explicitly
- Return errors from functions that can fail
- Use `log.Error()` for logging errors
- Return appropriate HTTP status codes

### API Response Format
- Use consistent JSON response format
- Include status, message, and data fields
- Handle errors gracefully with proper HTTP status codes

### Imports Organization
1. Standard library packages
2. Third-party packages
3. Local packages

Example:
```go
import (
    "context"
    "fmt"
    "log"

    "github.com/gofiber/fiber/v2"
    "github.com/joho/godotenv"

    "back-end/config"
    "back-end/handlers"
)
```

## Module Path
- The Go module is named `back-end`
- When importing local packages, use: `back-end/config`, `back-end/handlers`, etc.

## Common Patterns

### Handler Function Structure
```go
func HandlerName(c *fiber.Ctx) error {
    // Extract parameters/body
    // Validate input
    // Process business logic
    // Return response
    return c.JSON(fiber.Map{
        "status":  "success",
        "message": "Description",
        "data":    result,
    })
}
```

### Middleware Pattern
```go
func MiddlewareName() fiber.Handler {
    return func(c *fiber.Ctx) error {
        // Pre-processing logic
        err := c.Next()
        // Post-processing logic (optional)
        return err
    }
}
```

## Testing Guidelines
- Write unit tests for handlers and business logic
- Use table-driven tests when appropriate
- Mock external dependencies
- Test both success and error cases

## Security Considerations
- Always validate user input
- Use environment variables for sensitive data
- Implement proper authentication and authorization
- Use HTTPS in production
- Validate and sanitize all inputs

## Performance Notes
- The Fiber framework is designed for high performance
- Use connection pooling for database connections
- Implement proper caching strategies
- Monitor memory usage and goroutine leaks

## Deployment
- Build the application: `go build -o app main.go`
- Ensure all environment variables are set in production
- Use process managers like systemd or Docker for deployment
- Set `APP_ENV=production` in production environment

## Additional Instructions
- Always check for existing handlers before creating new ones
- Follow RESTful API conventions for route naming
- Use appropriate HTTP methods (GET, POST, PUT, DELETE)
- Implement proper logging throughout the application
- Handle graceful shutdown for production deployments
- Use consistent error messages and status codes