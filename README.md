# Fiber Backend Project

A modern backend API built with [Go](https://go.dev/) and [Fiber](https://gofiber.io/) framework.

## Features

- ⚡ High-performance HTTP framework built on Fasthttp
- 📁 Modular project structure with routes, handlers, and middleware
- 🔧 Easy configuration with environment variables
- 🛡️ CORS and logging middleware pre-configured
- 📝 RESTful API examples

## Prerequisites

- [Go 1.21](https://go.dev/dl/) or higher

## Installation

1. **Clone or navigate to the project directory**

```bash
cd /Users/thitinun.r/Project/back-end
```

2. **Install dependencies**

```bash
go mod tidy
```

3. **Create `.env` file from `.env.example` (optional)**

```bash
cp .env.example .env
```

## Running the Server

### Development Mode

```bash
go run main.go
```

The server will start on `http://localhost:3000`

### Build for Production

```bash
go build -o bin/server
./bin/server
```

## Project Structure

```
.
├── main.go              # Application entry point
├── go.mod              # Go module file
├── go.sum              # Dependency checksums
├── .env.example        # Example environment variables
├── .gitignore          # Git ignore file
├── README.md           # This file
├── routes/             # API route definitions
│   └── routes.go
├── handlers/           # Request handlers (optional)
│   └── handlers.go
├── middleware/         # Custom middleware
│   └── middleware.go
├── config/             # Configuration management
│   └── config.go
└── public/             # Static files (optional)
```

## API Endpoints

### Welcome
- `GET /` - Welcome message

### Health Check
- `GET /health` - Server health status

### Users (Examples)
- `GET /api/v1/users` - Get all users
- `GET /api/v1/users/:id` - Get user by ID
- `POST /api/v1/users` - Create new user
- `PUT /api/v1/users/:id` - Update user
- `DELETE /api/v1/users/:id` - Delete user

## Documentation

- [Fiber Documentation](https://docs.gofiber.io/)
- [Go Documentation](https://pkg.go.dev/)

## Development Tips

### Adding Routes

Edit `routes/routes.go` to add new routes:

```go
func SetupRoutes(app *fiber.App) {
    app.Get("/api/endpoint", handlerFunction)
}
```

### Adding Middleware

Edit `middleware/middleware.go` to add middleware:

```go
app.Use(middleware.New())
```

### Configuration

Add environment variables to `.env` file and load them using `config.LoadConfig()`

## License

MIT License - feel free to use this template for your projects

## Support

For issues and questions about Fiber, visit [Fiber GitHub](https://github.com/gofiber/fiber)
