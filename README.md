# Students API

A RESTful API built with Go for managing student information. This project uses SQLite for data persistence and the Go standard library's `net/http` for the HTTP server.

## Project Overview

The Students API provides endpoints to create, read, update, and delete student records. It features request validation, proper error handling, and structured logging.

**Version:** 1.0.0  
**Go Version:** 1.25.6

---

## Folder Structure

```
students_api/
├── cmd/
│   └── students_api/
│       └── main.go                      # Application entry point - sets up server and routes
│
├── config/
│   └── local.yaml                       # Local environment configuration file
│
├── internal/
│   ├── config/
│   │   └── config.go                    # Configuration management and loading
│   │
│   ├── http/
│   │   └── handlers/
│   │       └── student/
│   │           └── student.go           # HTTP request handlers for student endpoints
│   │
│   ├── storage/
│   │   ├── storage.go                   # Storage interface definition
│   │   └── sqlite/
│   │       └── sqlite.go                # SQLite implementation of the storage interface
│   │
│   ├── types/
│   │   └── types.go                     # Data type definitions (Student, UpdateStudent, Response)
│   │
│   └── utils/
│       └── response/
│           └── response.go              # Response formatting and error handling utilities
│
├── storage/
│   └── storage.db                       # SQLite database file (generated at runtime)
│
├── go.mod                               # Go module definition
└── README.md                            # This file
```

### Directory Descriptions

| Directory | Purpose |
|-----------|---------|
| `cmd/students_api/` | Application entry point and main server setup |
| `config/` | Configuration files for different environments |
| `internal/config/` | Configuration loading and validation |
| `internal/http/handlers/` | HTTP request handlers implementing business logic |
| `internal/storage/` | Data storage abstraction and SQLite implementation |
| `internal/types/` | Data model definitions and validation rules |
| `internal/utils/` | Utility functions (response formatting, etc.) |
| `storage/` | Runtime data storage (SQLite database) |

---

## API Endpoints

### Base URL
```
http://localhost:8080/api/students
```

### 1. Create a Student
**Endpoint:** `POST /api/students`  
**Description:** Creates a new student record

**Request Body:**
```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "age": 20
}
```

**Validation Rules:**
- `name`: Required, minimum 3 characters
- `email`: Required, must be a valid email format
- `age`: Required, positive integer

**Response (201 Created):**
```json
{
  "id": 1,
  "name": "John Doe",
  "email": "john@example.com",
  "age": 20
}
```

---

### 2. Get All Students
**Endpoint:** `GET /api/students`  
**Description:** Retrieves a list of all students

**Response (200 OK):**
```json
[
  {
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com",
    "age": 20
  },
  {
    "id": 2,
    "name": "Jane Smith",
    "email": "jane@example.com",
    "age": 21
  }
]
```

---

### 3. Get Student by ID
**Endpoint:** `GET /api/students/{id}`  
**Description:** Retrieves a specific student by their ID

**Path Parameters:**
- `id`: Student ID (integer)

**Response (200 OK):**
```json
{
  "id": 1,
  "name": "John Doe",
  "email": "john@example.com",
  "age": 20
}
```

**Error Response (500 Internal Server Error):**
```json
{
  "status": "Error",
  "message": "no student found with id 1"
}
```

---

### 4. Update Student (Full Replacement)
**Endpoint:** `PUT /api/students/{id}`  
**Description:** Completely replaces a student's information (requires all fields)

**Path Parameters:**
- `id`: Student ID (integer)

**Request Body:**
```json
{
  "name": "John Updated",
  "email": "john.updated@example.com",
  "age": 21
}
```

**Validation Rules:**
- All fields are required and must pass validation

**Response (200 OK):**
```json
{
  "id": 1,
  "name": "John Updated",
  "email": "john.updated@example.com",
  "age": 21
}
```

---

### 5. Patch Student (Partial Update)
**Endpoint:** `PATCH /api/students/{id}`  
**Description:** Partially updates a student's information (only provide fields to update)

**Path Parameters:**
- `id`: Student ID (integer)

**Request Body (all fields optional):**
```json
{
  "name": "John Patched",
  "email": "john.patched@example.com"
}
```

**Response (200 OK):**
```json
{
  "id": 1,
  "name": "John Patched",
  "email": "john.patched@example.com",
  "age": 20
}
```

---

### 6. Delete Student
**Endpoint:** `DELETE /api/students/{id}`  
**Description:** Deletes a student record

**Path Parameters:**
- `id`: Student ID (integer)

**Response (204 No Content):**
```
(empty body)
```

---

## Data Models

### Student
```go
type Student struct {
  Id    int64  `json:"id"`                                    // Unique identifier
  Name  string `json:"name" validate:"required,min=3"`       // Student name (3+ characters)
  Email string `json:"email" validate:"required,email"`      // Valid email address
  Age   int    `json:"age" validate:"required"`              // Student age
}
```

### UpdateStudent (for PATCH operations)
```go
type UpdateStudent struct {
  Name  *string `json:"name" validate:"omitempty,min=3"`     // Optional name (3+ characters if provided)
  Email *string `json:"email" validate:"omitempty,email"`    // Optional email (must be valid if provided)
  Age   *int    `json:"age" validate:"omitempty"`            // Optional age
}
```

### Response
```go
type Response struct {
  Status  string `json:"status"`    // "OK" for success, "Error" for failures
  Message string `json:"message"`   // Descriptive message or error details
}
```

---

## Configuration

The application uses a YAML configuration file specified via the `CONFIG_PATH` environment variable or `-config` flag.

### Configuration File Example (`config/local.yaml`)
```yaml
env: "dev"
storage_path: "storage/storage.db"
http_server:
  address: "localhost:8080"
```

### Configuration Parameters
- `env`: Environment name (e.g., "dev", "prod")
- `storage_path`: Path to SQLite database file
- `http_server.address`: Server address and port to bind to

---

## Getting Started

### Prerequisites
- Go 1.25.6 or higher
- Git (for cloning the repository)

### Installation

1. **Clone the repository:**
   ```bash
   git clone https://github.com/shaheerasim320/students-api.git
   cd students-api
   ```

2. **Install dependencies:**
   ```bash
   go mod download
   ```

### Running the Application

1. **Start the server:**
   ```bash
   go run ./cmd/students_api/main.go -config=config/local.yaml
   ```

   Or using environment variable:
   ```bash
   CONFIG_PATH=config/local.yaml go run ./cmd/students_api/main.go
   ```

2. **The server will start on:**
   ```
   http://localhost:8080
   ```

### Testing Endpoints

Using `curl`:

```bash
# Create a student
curl -X POST http://localhost:8080/api/students \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com","age":20}'

# Get all students
curl http://localhost:8080/api/students

# Get a specific student
curl http://localhost:8080/api/students/1

# Update a student
curl -X PUT http://localhost:8080/api/students/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"John Updated","email":"john@example.com","age":21}'

# Patch a student
curl -X PATCH http://localhost:8080/api/students/1 \
  -H "Content-Type: application/json" \
  -d '{"age":22}'

# Delete a student
curl -X DELETE http://localhost:8080/api/students/1
```

---

## Dependencies

| Dependency | Version | Purpose |
|-----------|---------|---------|
| `github.com/go-playground/validator/v10` | v10.30.1 | Request validation |
| `github.com/ilyakaznacheev/cleanenv` | v1.5.0 | Configuration management |
| `github.com/mattn/go-sqlite3` | v1.14.34 | SQLite database driver |

---

## Error Handling

The API returns structured error responses:

### Validation Error Example
```json
{
  "status": "Error",
  "message": "field Name is missing, field Email is invalid"
}
```

### General Error Example
```json
{
  "status": "Error",
  "message": "database connection failed"
}
```

---

## Logging

The application uses Go's `log/slog` package for structured logging. Log messages include:
- Server startup and shutdown events
- Request processing (create, read, update, delete operations)
- Errors and failures with context

Example log output:
```
2024-01-15T10:30:45Z INF database initialized env=dev version=1.0.0
2024-01-15T10:30:45Z INF server started address=localhost:8080
2024-01-15T10:30:50Z INF creating a student
2024-01-15T10:30:50Z INF user created successfully userId=1
```

---

## Database

The application uses SQLite for data persistence. The database is automatically initialized on first run.

### Students Table Schema
```sql
CREATE TABLE IF NOT EXISTS students (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT,
  email TEXT,
  age INTEGER
)
```

---

## License

This project is created by Shaheer Asim.

---

## Author

**Shaheer Asim**  
GitHub: [@shaheerasim320](https://github.com/shaheerasim320)
