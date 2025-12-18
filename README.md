# User API with DOB and Calculated Age

A RESTful API built with Go to manage users with their name and date of birth (DOB). The API dynamically calculates and returns a user's age when fetching user details.

## Tech Stack

- **Framework**: [GoFiber](https://gofiber.io/) - Fast HTTP web framework
- **Database**: PostgreSQL
- **Database Access**: [SQLC](https://sqlc.dev/) - Type-safe SQL code generation
- **Logging**: [Uber Zap](https://github.com/uber-go/zap) - Structured logging
- **Validation**: [go-playground/validator](https://github.com/go-playground/validator) - Input validation
- **Containerization**: Docker & Docker Compose

## Project Structure

```
├── cmd/server/main.go           # Application entry point
├── config/config.go             # Configuration management
├── db/
│   ├── migrations/              # SQL migration files
│   └── sqlc/                    # SQLC generated code
├── internal/
│   ├── handler/                 # HTTP handlers
│   ├── repository/              # Data access layer
│   ├── service/                 # Business logic
│   ├── routes/                  # Route definitions
│   ├── middleware/              # Custom middleware
│   ├── models/                  # DTOs and error types
│   └── logger/                  # Logger setup
├── sql/                         # SQL schema and queries
├── Dockerfile                   # Docker image definition
├── docker-compose.yml           # Docker Compose configuration
└── sqlc.yaml                    # SQLC configuration
```

## Prerequisites

- Go 1.21+
- PostgreSQL 15+
- Docker & Docker Compose (for containerized deployment)
- SQLC CLI (for code generation)

## Quick Start with Docker

The easiest way to run the application:

```bash
# Clone the repository
git clone https://github.com/saksham/user-api.git
cd user-api

# Start the application with Docker Compose
docker-compose up --build
```

The API will be available at `http://localhost:8080`.

## Local Development Setup

### 1. Install Dependencies

```bash
# Install Go dependencies
go mod download

# Install SQLC (if not already installed)
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
```

### 2. Setup PostgreSQL

```bash
# Create database
createdb users_db

# Run migrations
psql -d users_db -f db/migrations/000001_create_users_table.up.sql
```

### 3. Configure Environment

```bash
# Copy environment template
cp .env.example .env

# Edit .env with your database credentials
```

### 4. Generate SQLC Code (if modifying queries)

```bash
sqlc generate
```

### 5. Run the Application

```bash
go run ./cmd/server
```

## API Endpoints

### Health Check

```
GET /health
```

Response:
```json
{
  "status": "ok"
}
```

### Create User

```
POST /api/v1/users
```

Request:
```json
{
  "name": "Alice",
  "dob": "1990-05-10"
}
```

Response (201 Created):
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10"
}
```

### Get User by ID

```
GET /api/v1/users/:id
```

Response (200 OK):
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 34
}
```

### Update User

```
PUT /api/v1/users/:id
```

Request:
```json
{
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

Response (200 OK):
```json
{
  "id": 1,
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

### Delete User

```
DELETE /api/v1/users/:id
```

Response: `204 No Content`

### List All Users (with Pagination)

```
GET /api/v1/users?page=1&per_page=10
```

Response (200 OK):
```json
{
  "users": [
    {
      "id": 1,
      "name": "Alice",
      "dob": "1990-05-10",
      "age": 34
    }
  ],
  "total": 1,
  "page": 1,
  "per_page": 10,
  "total_pages": 1
}
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| SERVER_HOST | Server bind address | localhost |
| SERVER_PORT | Server port | 8080 |
| DB_HOST | PostgreSQL host | localhost |
| DB_PORT | PostgreSQL port | 5432 |
| DB_USER | Database username | postgres |
| DB_PASSWORD | Database password | postgres |
| DB_NAME | Database name | users_db |
| DB_SSLMODE | SSL mode | disable |
| ENVIRONMENT | Environment (development/production) | development |

## Running Tests

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run tests with coverage
go test -cover ./...

# Run specific test
go test -v ./internal/models -run TestCalculateAge
```

## Error Responses

All error responses follow a consistent format:

```json
{
  "code": 400,
  "message": "Error description"
}
```

### HTTP Status Codes

| Status | Description |
|--------|-------------|
| 200 OK | Successful read/update |
| 201 Created | Successful creation |
| 204 No Content | Successful deletion |
| 400 Bad Request | Invalid input or validation error |
| 404 Not Found | Resource not found |
| 500 Internal Server Error | Server error |

## Features

- **Dynamic Age Calculation**: Age is calculated from DOB at response time using Go's `time` package
- **Input Validation**: Request validation using struct tags
- **Structured Logging**: JSON logs in production, colored console logs in development
- **Request ID Tracking**: Unique X-Request-ID header for request tracing
- **Request Duration Logging**: Each request logs its duration
- **Pagination**: Configurable page size (1-100) for list endpoints
- **Graceful Shutdown**: Proper cleanup on SIGINT/SIGTERM
- **Docker Support**: Multi-stage Dockerfile and Docker Compose

## License

MIT
