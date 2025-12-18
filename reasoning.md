# Design Reasoning and Key Decisions

This document explains the architectural decisions and implementation choices made in building this User API.

## Architecture Overview

### Layered Architecture

The application follows a clean layered architecture with clear separation of concerns:

```
Handler → Service → Repository → Database
```

**Why this approach?**
- **Testability**: Each layer can be tested independently with mocked dependencies
- **Maintainability**: Changes in one layer don't affect others (e.g., switching databases only affects the repository)
- **Single Responsibility**: Each layer has a specific purpose
- **Dependency Inversion**: Higher layers depend on abstractions, not concrete implementations

### Layer Responsibilities

1. **Handler Layer** (`internal/handler/`)
   - HTTP-specific concerns only
   - Request parsing and response formatting
   - Status code mapping
   - No business logic

2. **Service Layer** (`internal/service/`)
   - Business logic and validation
   - Data transformation (DB model → API response)
   - Age calculation
   - Logging of key actions

3. **Repository Layer** (`internal/repository/`)
   - Database operations abstraction
   - Wraps SQLC-generated code
   - Error translation (pgx.ErrNoRows → semantic errors)

## Key Design Decisions

### 1. SQLC Over ORM

**Decision**: Use SQLC for database access instead of an ORM like GORM.

**Reasoning**:
- **Type Safety**: SQL queries are validated at compile time
- **Performance**: No runtime reflection overhead
- **Explicit SQL**: Full control over queries, no hidden N+1 problems
- **Simplicity**: Generated code is plain Go, easy to understand
- **Debugging**: Actual SQL is visible in source files

**Trade-offs**:
- More upfront SQL writing
- Manual schema sync needed (handled via migrations)

### 2. Dynamic Age Calculation

**Decision**: Store only DOB in the database, calculate age at response time.

**Reasoning**:
- **Accuracy**: Age changes over time; storing it would require daily updates
- **Single Source of Truth**: DOB is the authoritative data
- **Performance**: Age calculation is O(1) and trivial in Go
- **Consistency**: No risk of stale age values

**Implementation**:
```go
func CalculateAge(dob time.Time) int {
    now := time.Now()
    years := now.Year() - dob.Year()
    // Adjust if birthday hasn't occurred this year
    if now.Month() < dob.Month() ||
       (now.Month() == dob.Month() && now.Day() < dob.Day()) {
        years--
    }
    return years
}
```

### 3. Response Format Differentiation

**Decision**: POST/PUT return `{id, name, dob}` while GET returns `{id, name, dob, age}`.

**Reasoning**:
- **Task Specification**: Matches the provided API examples exactly
- **Semantic Correctness**: Create/Update are input operations; age is derived
- **Consistency**: All GET operations (single and list) include age

### 4. Validation at Service Layer

**Decision**: Centralize validation in the service layer using `go-playground/validator`.

**Reasoning**:
- **Single Point**: One place for all validation rules
- **Struct Tags**: Declarative, readable validation rules
- **Reusability**: Same validation regardless of how service is called
- **User-Friendly Errors**: Format validation errors into readable messages

### 5. Uber Zap for Logging

**Decision**: Use Zap with environment-based configuration.

**Reasoning**:
- **Performance**: Zap is one of the fastest Go logging libraries
- **Structured Logging**: JSON output in production for log aggregation
- **Developer Experience**: Colored console output in development
- **Context**: Named loggers for different components (handler, service, http)

**Configuration**:
- Development: Console encoding, debug level, colored output
- Production: JSON encoding, info level, ISO8601 timestamps

### 6. Middleware Design

**Request ID Middleware**:
- Generates UUID if X-Request-ID not present
- Stores in context for downstream use
- Sets response header for client correlation

**Request Logger Middleware**:
- Records start time before handler
- Logs method, path, status, duration, IP after handler
- Includes request ID for correlation

### 7. Error Handling Strategy

**Decision**: Custom `APIError` type with predefined errors.

**Reasoning**:
- **Consistency**: All errors have same JSON structure
- **HTTP Mapping**: Error code maps directly to HTTP status
- **Extensibility**: Easy to add new error types
- **Testability**: Errors can be compared by reference

**Error Response Format**:
```json
{
  "code": 404,
  "message": "User not found"
}
```

### 8. Pagination Design

**Decision**: Offset-based pagination with configurable page size.

**Implementation**:
- Default page: 1
- Default per_page: 10
- Max per_page: 100 (prevents abuse)
- Returns total count and total pages for UI pagination

**Why Offset-Based**:
- Simple to implement
- Works well for small-to-medium datasets
- Standard pattern users expect

**Trade-off**: For very large datasets, cursor-based pagination would be more efficient.

### 9. Configuration Management

**Decision**: Environment variables with `.env` file support.

**Reasoning**:
- **12-Factor App**: Config in environment is a best practice
- **Docker Friendly**: Easy to override in containers
- **Security**: Secrets not in code
- **Local Development**: `.env` file for convenience

### 10. Docker Strategy

**Multi-Stage Build**:
1. Build stage: golang:1.21-alpine with all build tools
2. Runtime stage: alpine:3.18 with only the binary

**Benefits**:
- Small image size (~15MB vs ~1GB)
- No Go runtime or build tools in production
- Reduced attack surface

**Docker Compose**:
- PostgreSQL with health check
- API waits for healthy database
- Automatic migration via init script

## Project Structure Rationale

```
/cmd/server/           # Application entry points
/config/               # Configuration loading
/db/                   # Database-related files
  /migrations/         # Version-controlled migrations
  /sqlc/               # Generated (gitignored in real project)
/internal/             # Private application code
  /handler/            # HTTP handlers
  /service/            # Business logic
  /repository/         # Data access
  /middleware/         # HTTP middleware
  /models/             # DTOs and errors
  /logger/             # Logging setup
  /routes/             # Route configuration
/sql/                  # SQL source files
```

**Why `/internal/`**:
- Go's compiler enforces that `/internal` packages cannot be imported by external projects
- Clearly communicates "private" packages

**Why separate `/sql/` and `/db/sqlc/`**:
- `/sql/` contains source SQL (versioned)
- `/db/sqlc/` contains generated code (could be gitignored)
- Clear distinction between authored and generated code

## Testing Strategy

**Unit Tests Focus**:
- `CalculateAge` function (core business logic)
- Edge cases: leap years, birthdays today/tomorrow/yesterday
- Benchmarks for performance verification

**Why Test Age Calculation**:
- Critical business logic
- Edge cases are subtle (month/day comparison)
- Easy to get wrong

## Future Considerations

If scaling the application, consider:

1. **Database Connection Pooling**: pgxpool is already configured
2. **Caching**: Add Redis for frequently accessed users
3. **Rate Limiting**: Fiber has middleware available
4. **API Versioning**: Already using `/api/v1` prefix
5. **Cursor Pagination**: For large datasets
6. **OpenAPI/Swagger**: Generate from code or spec-first

## Conclusion

The architecture prioritizes:
- **Simplicity**: Only complexity needed for the task
- **Correctness**: Type-safe database access, proper age calculation
- **Maintainability**: Clear layer boundaries, single responsibilities
- **Production Readiness**: Structured logging, graceful shutdown, Docker support
