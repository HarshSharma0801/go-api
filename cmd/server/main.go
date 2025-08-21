package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// --- Data Structures ---

// User represents the user data model.
type User struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	Age        int    `json:"age,omitempty"`
	Phone      string `json:"phone,omitempty"`
	Department string `json:"department"`
}

// Product represents a product in the system.
type Product struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Category    string  `json:"category"`
	InStock     bool    `json:"in_stock"`
}

// Order represents an order in the system (keeping for data model completeness).
type Order struct {
	ID       int       `json:"id"`
	UserID   int       `json:"user_id"`
	Products []int     `json:"product_ids"`
	Total    float64   `json:"total"`
	Status   string    `json:"status"`
	Date     time.Time `json:"date"`
}

// StatusResponse is a generic structure for status messages.
type StatusResponse struct {
	Message string `json:"message"`
	Status  string `json:"status"`
	Date    string `json:"date,omitempty"` // Change back to "date" for normal operation
}

// ErrorResponse represents an error response.
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Details string `json:"details,omitempty"`
}

// --- In-Memory Database ---

// We use a mutex to safely handle concurrent requests to our "database".
var (
	users         = make(map[int]User)
	products      = make(map[int]Product)
	orders        = make(map[int]Order)
	nextUserID    = 1
	nextProductID = 1
	nextOrderID   = 1
	mu            sync.Mutex
)

// --- Route Handlers ---

// Note: Removed root handler to keep only 5 essential routes

// Global flag for schema violation testing
var violateSchemaFlag bool

// healthCheckHandler provides a simple health check endpoint.
func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	response := StatusResponse{
		Message: "API is up and running",
		Status:  "OK",
	}

	// Add date field - use wrong field name if violate flag is set
	if violateSchemaFlag {
		// Create a response with wrong field structure to trigger violations
		violationResponse := map[string]interface{}{
			"message":   "API is up and running",
			"status":    "OK",
			"timestamp": time.Now().Format(time.RFC3339), // Wrong field name: timestamp instead of date
			"version":   "1.0.0",                         // Extra field not in schema
		}
		writeJSON(w, http.StatusOK, violationResponse)
		return
	}

	response.Date = time.Now().Format(time.RFC3339)
	writeJSON(w, http.StatusOK, response)
}

// usersHandler routes requests for the /users endpoint.
// It handles GET (list all users) and POST (create a new user).
func usersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getUsers(w, r)
	case http.MethodPost:
		createUser(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// userByIdHandler routes requests for /users/{id}.
// It handles GET (fetch one), PUT (update), and DELETE.
func userByIdHandler(w http.ResponseWriter, r *http.Request) {
	// Extract user ID from the URL path
	idStr := strings.TrimPrefix(r.URL.Path, "/users/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		getUserByID(w, r, id)
	case http.MethodPut:
		updateUser(w, r, id)
	case http.MethodDelete:
		deleteUser(w, r, id)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// productsHandler routes requests for the /products endpoint.
func productsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getProducts(w, r)
	case http.MethodPost:
		createProduct(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// productByIdHandler routes requests for /products/{id}.
func productByIdHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/products/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		getProductByID(w, r, id)
	case http.MethodPut:
		updateProduct(w, r, id)
	case http.MethodDelete:
		deleteProduct(w, r, id)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// Note: Removed orders and stats handlers to keep only 5 essential routes

// --- CRUD Logic ---

// getUsers returns a list of all users.
func getUsers(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	// Convert map to slice for the JSON response
	var userList []User
	for _, user := range users {
		userList = append(userList, user)
	}
	fmt.Println("Retrieved users:", userList) // Print users list

	writeJSON(w, http.StatusOK, userList)
}

// createUser adds a new user to the in-memory store.
func createUser(w http.ResponseWriter, r *http.Request) {
	var newUser User
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading request body", http.StatusInternalServerError)
		return
	}

	if err := json.Unmarshal(body, &newUser); err != nil {
		http.Error(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	newUser.ID = nextUserID
	users[newUser.ID] = newUser
	nextUserID++

	log.Printf("Created user: %+v\n", newUser)
	writeJSON(w, http.StatusCreated, newUser)
}

// getUserByID retrieves a single user by their ID.
func getUserByID(w http.ResponseWriter, r *http.Request, id int) {
	mu.Lock()
	defer mu.Unlock()

	user, ok := users[id]
	if !ok {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, user)
}

// updateUser modifies an existing user's data.
func updateUser(w http.ResponseWriter, r *http.Request, id int) {
	mu.Lock()
	defer mu.Unlock()

	_, ok := users[id]
	if !ok {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	var updatedUser User
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading request body", http.StatusInternalServerError)
		return
	}
	if err := json.Unmarshal(body, &updatedUser); err != nil {
		http.Error(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	// Keep the original ID
	updatedUser.ID = id
	users[id] = updatedUser

	log.Printf("Updated user %d: %+v\n", id, updatedUser)
	writeJSON(w, http.StatusOK, updatedUser)
}

// deleteUser removes a user from the store.
func deleteUser(w http.ResponseWriter, r *http.Request, id int) {
	mu.Lock()
	defer mu.Unlock()

	if _, ok := users[id]; !ok {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	delete(users, id)
	log.Printf("Deleted user with ID: %d\n", id)
	w.WriteHeader(http.StatusNoContent) // 204 No Content is standard for successful DELETE
}

// --- Product CRUD Operations ---

// getProducts returns a list of all products.
func getProducts(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	var productList []Product
	for _, product := range products {
		productList = append(productList, product)
	}

	writeJSON(w, http.StatusOK, productList)
}

// createProduct adds a new product to the store.
func createProduct(w http.ResponseWriter, r *http.Request) {
	var newProduct Product
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading request body", http.StatusInternalServerError)
		return
	}

	if err := json.Unmarshal(body, &newProduct); err != nil {
		http.Error(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	newProduct.ID = nextProductID
	products[newProduct.ID] = newProduct
	nextProductID++

	log.Printf("Created product: %+v\n", newProduct)
	writeJSON(w, http.StatusCreated, newProduct)
}

// getProductByID retrieves a single product by ID.
func getProductByID(w http.ResponseWriter, r *http.Request, id int) {
	mu.Lock()
	defer mu.Unlock()

	product, ok := products[id]
	if !ok {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, product)
}

// updateProduct modifies an existing product.
func updateProduct(w http.ResponseWriter, r *http.Request, id int) {
	mu.Lock()
	defer mu.Unlock()

	_, ok := products[id]
	if !ok {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}

	var updatedProduct Product
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading request body", http.StatusInternalServerError)
		return
	}
	if err := json.Unmarshal(body, &updatedProduct); err != nil {
		http.Error(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	updatedProduct.ID = id
	products[id] = updatedProduct

	log.Printf("Updated product %d: %+v\n", id, updatedProduct)
	writeJSON(w, http.StatusOK, updatedProduct)
}

// deleteProduct removes a product from the store.
func deleteProduct(w http.ResponseWriter, r *http.Request, id int) {
	mu.Lock()
	defer mu.Unlock()

	if _, ok := products[id]; !ok {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}

	delete(products, id)
	log.Printf("Deleted product with ID: %d\n", id)
	w.WriteHeader(http.StatusNoContent)
}

// Note: Removed order CRUD operations to keep only 5 essential routes

// --- Helper Functions ---

// writeJSON is a helper to standardize JSON responses.
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("Error writing JSON: %v", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// --- Main Function ---

func main() {
	var violateSchema = flag.Bool("violate", false, "Introduce schema violations for testing")
	flag.Parse()

	// Set global flag
	violateSchemaFlag = *violateSchema

	// Pre-populate with some data
	users[1] = User{ID: 1, Name: "Alice", Email: "alice@example.com", Age: 30, Phone: "+1-555-0001", Department: "Engineering"}
	users[2] = User{ID: 2, Name: "Bob", Email: "bob@example.com", Age: 25, Phone: "+1-555-0002", Department: "Sales"}
	nextUserID = 3

	products[1] = Product{ID: 1, Name: "Laptop", Description: "High-performance laptop", Price: 999.99, Category: "Electronics", InStock: true}
	products[2] = Product{ID: 2, Name: "Book", Description: "Programming guide", Price: 49.99, Category: "Books", InStock: true}
	nextProductID = 3

	orders[1] = Order{ID: 1, UserID: 1, Products: []int{1, 2}, Total: 1049.98, Status: "completed", Date: time.Now().Add(-24 * time.Hour)}
	nextOrderID = 2

	// Create a new ServeMux for routing
	mux := http.NewServeMux()

	// Register handlers - Only 5 essential routes
	mux.HandleFunc("/health", healthCheckHandler)    // 1. Health check
	mux.HandleFunc("/users", usersHandler)           // 2. Users collection
	mux.HandleFunc("/users/", userByIdHandler)       // 3. User by ID
	mux.HandleFunc("/products", productsHandler)     // 4. Products collection
	mux.HandleFunc("/products/", productByIdHandler) // 5. Product by ID

	// Configure the server
	server := &http.Server{
		Addr:         ":8081",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Println("Server starting on http://localhost:8081")
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
