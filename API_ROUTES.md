# Go API - 5 Essential Routes

This document describes the simplified API with only 5 essential routes for automatic OpenAPI schema generation.

## 📋 API Routes Overview

| #   | Route            | Method           | Description                   | Example                                                    |
| --- | ---------------- | ---------------- | ----------------------------- | ---------------------------------------------------------- |
| 1   | `/health`        | GET              | Health check endpoint         | `GET /health`                                              |
| 2   | `/users`         | GET, POST        | Users collection              | `GET /users`, `POST /users`                                |
| 3   | `/users/{id}`    | GET, PUT, DELETE | Individual user operations    | `GET /users/1`, `PUT /users/1`, `DELETE /users/1`          |
| 4   | `/products`      | GET, POST        | Products collection           | `GET /products`, `POST /products`                          |
| 5   | `/products/{id}` | GET, PUT, DELETE | Individual product operations | `GET /products/1`, `PUT /products/1`, `DELETE /products/1` |

## 🎯 Route Details

### 1. Health Check

- **Route**: `GET /health`
- **Purpose**: Verify API server is running
- **Response**: `{"message": "API is up and running", "status": "OK"}`

### 2. Users Collection

- **Route**: `GET /users`
- **Purpose**: Retrieve all users
- **Response**: Array of user objects

- **Route**: `POST /users`
- **Purpose**: Create new user
- **Request Body**: `{"name": "...", "email": "...", "age": 30, "phone": "..."}`
- **Response**: Created user object with assigned ID

### 3. User by ID

- **Route**: `GET /users/{id}`
- **Purpose**: Get specific user by ID
- **Response**: User object or 404 if not found

- **Route**: `PUT /users/{id}`
- **Purpose**: Update existing user
- **Request Body**: Complete user object
- **Response**: Updated user object

- **Route**: `DELETE /users/{id}`
- **Purpose**: Delete user
- **Response**: 204 No Content

### 4. Products Collection

- **Route**: `GET /products`
- **Purpose**: Retrieve all products
- **Response**: Array of product objects

- **Route**: `POST /products`
- **Purpose**: Create new product
- **Request Body**: `{"name": "...", "description": "...", "price": 99.99, "category": "...", "in_stock": true}`
- **Response**: Created product object with assigned ID

### 5. Product by ID

- **Route**: `GET /products/{id}`
- **Purpose**: Get specific product by ID
- **Response**: Product object or 404 if not found

- **Route**: `PUT /products/{id}`
- **Purpose**: Update existing product
- **Request Body**: Complete product object
- **Response**: Updated product object

- **Route**: `DELETE /products/{id}`
- **Purpose**: Delete product
- **Response**: 204 No Content

## 📊 Data Models

### User Model

```json
{
  "id": 1,
  "name": "Alice",
  "email": "alice@example.com",
  "age": 30,
  "phone": "+1-555-0001"
}
```

### Product Model

```json
{
  "id": 1,
  "name": "Laptop",
  "description": "High-performance laptop",
  "price": 999.99,
  "category": "Electronics",
  "in_stock": true
}
```

## 🔄 Schema Evolution

The API supports schema evolution through additional fields:

### Extended User Example

```json
{
  "id": 1,
  "name": "Alice",
  "email": "alice@example.com",
  "age": 30,
  "phone": "+1-555-0001",
  "department": "Engineering", // New field
  "salary": 75000, // New field
  "skills": ["Go", "API"] // New field
}
```

### Extended Product Example

```json
{
  "id": 1,
  "name": "Gaming Laptop",
  "description": "High-performance gaming laptop",
  "price": 1299.99,
  "category": "Electronics",
  "in_stock": true,
  "brand": "TechCorp", // New field
  "warranty": "2 years", // New field
  "weight": 2.5 // New field
}
```

## ⚡ Error Responses

### Common Error Codes

- **400 Bad Request**: Invalid JSON or malformed request
- **404 Not Found**: Resource doesn't exist
- **405 Method Not Allowed**: HTTP method not supported for endpoint
- **500 Internal Server Error**: Server-side error

### Example Error Responses

```
GET /users/99999 → 404 "User not found"
GET /products/invalid → 400 "Invalid product ID"
PATCH /users/1 → 405 "Method not allowed"
```

## 🚀 Getting Started

1. **Start the server**:

   ```bash
   go run cmd/server/main.go
   ```

2. **Test with curl** (see `curl_commands.txt` for all commands):

   ```bash
   curl http://localhost:8081/health
   curl http://localhost:8081/users
   ```

3. **Run automated demos**:

   ```bash
   ./quick_start.sh demo
   ```

4. **Check generated schema**:
   ```bash
   cat schema/api.yml
   ```

## 📋 Removed Routes

For simplicity, the following routes were removed from the original implementation:

- `/` (root endpoint)
- `/stats` (API statistics)
- `/orders` and `/orders/{id}` (orders management)

This keeps the API focused on the core functionality needed to demonstrate automatic OpenAPI schema generation and validation.

## 🎯 Benefits of Simplified API

1. **Easier to understand**: Clear focus on 5 essential routes
2. **Comprehensive coverage**: Demonstrates all CRUD operations
3. **Schema evolution**: Shows how schemas adapt to new fields
4. **Error handling**: Tests validation with 404s and 400s
5. **Real-world scenarios**: Users and Products are common API patterns

The simplified API maintains all the core functionality for demonstrating automatic schema generation while being much easier to follow and test.
