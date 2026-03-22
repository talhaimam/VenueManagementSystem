# Lawn Management System - Backend

A comprehensive marquee/marriage lawn management system built with Go, featuring venue management, bidding system, and multi-country support.

## Technology Stack

- **Language**: Go 1.22
- **Web Framework**: Gorilla Mux
- **Database**: PostgreSQL
- **Architecture**: Monolith with Clean Architecture principles

## Project Structure

```
Backend/
├── cmd/
│   └── api/
│       └── main.go              # Application entry point
├── internal/
│   ├── http/                    # HTTP layer
│   │   ├── handlers/           # HTTP request handlers
│   │   ├── middleware/         # HTTP middleware
│   │   └── routes.go           # Route definitions
│   ├── services/               # Business logic layer
│   ├── repository/             # Data access layer
│   ├── models/                 # Domain models
│   └── database/               # Database connection
├── pkg/                        # Public packages
│   ├── config/                 # Configuration management
│   └── utils/                  # Utility functions
├── migrations/                 # Database migrations
├── .env.example               # Example environment variables
├── go.mod                     # Go modules
└── README.md                  # This file
```

## Getting Started

### Prerequisites

- Go 1.22 or higher
- PostgreSQL 12 or higher
- Git

### Installation

1. Clone the repository:
```bash
cd Backend
```

2. Copy the environment file and configure:
```bash
cp .env.example .env
# Edit .env with your configuration
```

3. Install dependencies:
```bash
go mod download
```

4. Set up the PostgreSQL database:
```bash
# Create database
createdb lawn_management

# Run migrations (to be added)
```

5. Run the application:
```bash
go run cmd/api/main.go
```

The server will start on `http://localhost:8080` (or the port specified in your .env file)

## API Endpoints

### Health Check
- `GET /api/v1/health` - Check API health status

### Future Endpoints
Additional endpoints will be documented as they are implemented.

## Development

### Running in Development Mode
```bash
go run cmd/api/main.go
```

### Building for Production
```bash
go build -o bin/api cmd/api/main.go
./bin/api
```

### Testing
```bash
go test ./...
```

## Environment Variables

See `.env.example` for all available configuration options.

Required variables:
- `DB_HOST` - Database host
- `DB_PORT` - Database port
- `DB_USER` - Database user
- `DB_PASSWORD` - Database password
- `DB_NAME` - Database name

## Features (Planned)

- User authentication and authorization
- Venue management (CRUD operations)
- Multi-country catalog support
- Bidding system for venues
- Direct booking system
- Administrator dashboard
- Customer booking interface

## Architecture

This project follows clean architecture principles:
- **HTTP Layer**: Handles HTTP requests and responses
- **Service Layer**: Contains business logic
- **Repository Layer**: Manages data persistence
- **Models**: Domain entities

## Contributing

1. Follow Go coding standards
2. Write tests for new features
3. Update documentation as needed

## License

Proprietary - All rights reserved
