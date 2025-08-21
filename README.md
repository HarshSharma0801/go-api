# Go API with Automatic OpenAPI Schema Generation

This project demonstrates a sophisticated Go API system with automatic OpenAPI schema generation, validation, and assertion capabilities. The system automatically creates and maintains OpenAPI 3.0 specifications based on live API interactions.

## 🚀 Features

- **Automatic Schema Generation**: OpenAPI schemas are generated automatically from HTTP requests and responses
- **Live Schema Evolution**: Schemas evolve in real-time as new fields are added to API responses
- **Schema Assertion & Validation**: Every API response is validated against the current schema
- **Backward Compatibility**: New fields are added gracefully without breaking existing schemas
- **Real-time Documentation**: Complete OpenAPI 3.0 specification is maintained automatically
- **Simple & Focused API**: 5 essential routes covering Users and Products
- **REAL Violation Detection**: True schema comparison that detects field removals, type changes, and additions
- **Individual Endpoint Testing**: Test any single endpoint or group of endpoints independently
- **Field Change Tracking**: Smart detection of breaking vs non-breaking schema changes

## 📋 What You Get

✅ **Simplified API Server** with 5 essential endpoints:

1. **Health Check**: `/health` (GET)
2. **Users Collection**: `/users` (GET, POST)
3. **User by ID**: `/users/{id}` (GET, PUT, DELETE)
4. **Products Collection**: `/products` (GET, POST)
5. **Product by ID**: `/products/{id}` (GET, PUT, DELETE)

✅ **Smart Client** that automatically:

- Generates OpenAPI schemas from API interactions
- Validates responses against existing schemas
- Logs schema violations without breaking the flow
- Handles schema evolution seamlessly

✅ **Enhanced Smart Client** with:

- **Individual endpoint testing** (`-mode=health`, `-mode=users`, `-mode=products`)
- **Single endpoint testing** (`-mode=single -endpoint=/path`)
- **REAL schema violation detection** (field removals, type changes)
- **Smart change categorization** (SCHEMA UPDATE vs SCHEMA VIOLATION)
- Built-in demonstration modes (basic, evolution, assertions, violations)
- Interactive manual testing interface
- Automated schema generation and validation
- Real-time error handling and logging

## 🏗️ Project Structure

```
go-api/
├── cmd/
│   ├── server/main.go              # API server with 5 essential routes
│   └── client/main.go              # Smart client with enhanced violation detection
├── schema/
│   └── api.yml                     # Auto-generated OpenAPI specification
├── quick_start.sh                  # Quick start and demo script
├── validate_setup.sh               # System validation script
├── test_schema_violations.sh       # Automated violation testing script
├── test_field_removal.sh           # Field removal testing guide
├── INDIVIDUAL_TESTING_GUIDE.txt    # Step-by-step individual endpoint testing
├── MANUAL_TESTING_GUIDE.txt        # Complete client-based testing guide
├── TESTING_CHEATSHEET.txt          # Quick command reference
├── curl_commands.txt               # curl reference (for comparison)
├── API_ROUTES.md                   # Detailed API documentation
├── go.mod                          # Go module dependencies
└── README.md                       # This file
```

## 🚀 Quick Start

### 1. Start the API Server

```bash
# Start the enhanced API server
go run cmd/server/main.go
```

The server will start on `http://localhost:8081` and display:

```
Server starting on http://localhost:8081
```

### 2. Run Client-Based Testing

Use the smart client for all testing:

#### Quick Complete Demo

```bash
./quick_start.sh demo
```

- Automatically starts server if needed
- Runs complete demonstration
- Shows all features in action

#### Manual Client Testing (Enhanced with Real Violation Detection)

```bash
# Build the client
go build -o test_client cmd/client/main.go

# Individual endpoint testing
./test_client -mode=health      # Health endpoint only
./test_client -mode=users       # Users endpoints only
./test_client -mode=products    # Products endpoints only

# Test any specific endpoint
./test_client -mode=single -endpoint=/health
./test_client -mode=single -endpoint=/users/1

# Complete testing modes
./test_client -mode=basic       # All 5 routes
./test_client -mode=evolution   # Schema evolution
./test_client -mode=assertions  # Error handling
./test_client -mode=interactive # Interactive menu

# REAL schema violation testing
./test_schema_violations.sh     # Automated violation testing
./test_client -mode=violations  # Violation testing guide
```

#### Real Schema Violation Testing

Experience actual schema violation detection:

```bash
# 1. Generate baseline schema
rm -f schema/api.yml
./test_client -mode=health

# 2. Start server with violations
go run cmd/server/main.go -violate

# 3. Test against modified server
./test_client -mode=health
# Expected: SCHEMA VIOLATION messages for field changes
```

### 3. System Validation

Validate your setup before testing:

```bash
./validate_setup.sh
```

## 🧬 How Schema Evolution Works

### Initial Schema Generation

When you make your first API call (e.g., `GET /users`), the system:

1. Captures the request and response
2. Analyzes the JSON structure
3. Generates OpenAPI schema definitions
4. Saves the schema to `schema/api.yml`

### Schema Evolution

When responses include new fields:

1. The system detects additional properties
2. **Logs new fields as INFO** (not violations)
3. Updates the schema to include new fields
4. Maintains backward compatibility
5. Preserves existing field definitions

### Example Evolution:

**Initial User Response:**

```json
{
  "id": 1,
  "name": "Alice",
  "email": "alice@example.com"
}
```

**Evolved User Response:**

```json
{
  "id": 1,
  "name": "Alice",
  "email": "alice@example.com",
  "age": 30, // New field
  "phone": "+1-555-0001", // New field
  "department": "Engineering" // New field
}
```

The schema automatically evolves to include the new fields while preserving the original structure.

## ⚡ Schema Assertion & Validation

### What Gets Validated

- **Response structure** against expected schema
- **Data types** for all fields
- **Required fields** presence
- **Response codes** against documented codes

### What Triggers Violations

- Type mismatches (string vs number)
- Missing required fields
- Unexpected response codes
- Structural differences

### What Doesn't Trigger Violations

- **New fields in responses** (logged as INFO)
- **Error responses (4xx, 5xx)** that aren't yet documented
- **Plain text error messages** (like "User not found")
- Additional properties in objects
- Extended arrays

### Example Violations:

```
VIOLATION: Type mismatch at price: expected number, got string
VIOLATION: Required field 'email' missing from response
```

### Example INFO Messages (Not Violations):

```
INFO: New property 'department' found at user (not a violation, just logging)
INFO: Plain text error response detected: User not found (skipping JSON validation)
INFO: Error response code 404 not yet documented in schema (this is normal for error cases)
```

## 📊 Generated OpenAPI Schema

The system generates a complete OpenAPI 3.0 specification including:

- **API Information** (title, version, description)
- **Server Configuration** (base URLs)
- **Path Definitions** (all endpoints and methods)
- **Request/Response Schemas** (complete data models)
- **Parameter Definitions** (path, query, header parameters)
- **Response Codes** (all observed status codes)

Sample generated schema structure:

```yaml
openapi: 3.0.3
info:
  title: Go API
  version: 1.0.0
  description: Auto-generated OpenAPI specification
servers:
  - url: http://localhost:8081
    description: Development server
paths:
  /users:
    get:
      summary: GET /users
      responses:
        "200":
          description: OK
          content:
            application/json:
              schema:
                type: array
                items:
                  type: object
                  properties:
                    id:
                      type: integer
                    name:
                      type: string
                    email:
                      type: string
                      format: email
                    age:
                      type: integer
                    phone:
                      type: string
```

## 🔧 Technical Details

### Schema Generation Process

1. **Request Capture**: HTTP method, path, headers, and body
2. **Response Capture**: Status code, headers, and body
3. **JSON Analysis**: Deep inspection of request/response structures
4. **Type Inference**: Automatic detection of data types and formats
5. **Schema Merging**: Integration with existing schema definitions
6. **Validation**: Assertion against current schema
7. **Evolution**: Updates for new fields and structures

### Key Components

#### SchemaManager

- Loads/saves OpenAPI specifications
- Generates schemas from JSON data
- Validates responses against schemas
- Manages schema evolution

#### APIClient

- Makes HTTP requests to the API
- Automatically triggers schema generation
- Performs schema validation
- Provides demonstration methods

#### Validation Engine

- Recursive schema validation
- Type checking and format validation
- Violation detection and logging
- Flexible assertion rules

## 🎯 Use Cases

### Development

- **API Documentation**: Automatically maintain up-to-date API docs
- **Contract Testing**: Validate API responses against expected schemas
- **Regression Testing**: Detect breaking changes in API responses

### Testing

- **Schema Evolution Testing**: Verify backward compatibility
- **Response Validation**: Ensure API responses match specifications
- **Error Handling**: Test assertion capabilities with invalid responses

### Production Monitoring

- **API Compliance**: Monitor live API responses against schemas
- **Change Detection**: Identify when APIs evolve or break
- **Documentation Sync**: Keep documentation current with implementation

## 🚨 Troubleshooting

### Server Won't Start

```bash
# Check if port 8081 is available
lsof -i :8081

# Kill existing processes if needed
pkill -f "go run cmd/server/main.go"
```

### Schema Not Generated

- Ensure `schema/` directory exists and is writable
- Check client logs for schema generation errors
- Verify API server is responding correctly

### Build Failures

```bash
# Clean module cache
go clean -modcache

# Reinstall dependencies
go mod tidy
```

### Permission Issues

```bash
# Make scripts executable
chmod +x demo_*.sh

# Create schema directory
mkdir -p schema
```

## 📈 Performance

The schema generation system is designed for efficiency:

- **Minimal Overhead**: Schema operations add <10ms per request
- **Smart Caching**: Existing schemas are loaded once and reused
- **Efficient Updates**: Only changed parts of schemas are updated
- **Non-blocking**: Schema operations don't block API responses

## 🔮 Advanced Usage

### Custom Schema Paths

```bash
go run cmd/client/main.go -schema=custom/path/schema.yml
```

### Different API URLs

```bash
go run cmd/client/main.go -url=http://api.example.com
```

### Programmatic Usage

```go
client := NewAPIClient("http://localhost:8081", "schema/api.yml")
response, err := client.GetUsers()
// Schema generation and validation happen automatically
```

## 🎉 Summary

This system demonstrates a powerful approach to API development where:

1. **Documentation writes itself** from live API interactions
2. **Schemas evolve gracefully** with your API changes
3. **Validation happens automatically** without breaking functionality
4. **Backward compatibility** is maintained automatically
5. **Developer experience** is enhanced with real-time feedback

The result is a self-documenting, self-validating API system that grows with your application while maintaining reliability and compliance.

---

## 🚀 Next Steps

After running the demonstrations:

1. **Examine** the generated `schema/api.yml` file
2. **Review** the assertion logs for validation insights
3. **Experiment** with the interactive client
4. **Integrate** the schema generation into your own APIs
5. **Extend** the system for your specific use cases

**Happy API building!** 🎯
