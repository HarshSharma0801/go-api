package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v2"
)

// Color constants for output
const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorBlue   = "\033[34m"
	ColorYellow = "\033[33m"
)

// OpenAPISpec represents the OpenAPI 3.0 specification structure
type OpenAPISpec struct {
	OpenAPI    string                 `json:"openapi" yaml:"openapi"`
	Info       OpenAPIInfo            `json:"info" yaml:"info"`
	Servers    []OpenAPIServer        `json:"servers,omitempty" yaml:"servers,omitempty"`
	Paths      map[string]OpenAPIPath `json:"paths" yaml:"paths"`
	Components *OpenAPIComponents     `json:"components,omitempty" yaml:"components,omitempty"`
}

type OpenAPIInfo struct {
	Title       string `json:"title" yaml:"title"`
	Version     string `json:"version" yaml:"version"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
}

type OpenAPIServer struct {
	URL         string `json:"url" yaml:"url"`
	Description string `json:"description,omitempty" yaml:"description,omitempty"`
}

type OpenAPIPath struct {
	Get    *OpenAPIOperation `json:"get,omitempty" yaml:"get,omitempty"`
	Post   *OpenAPIOperation `json:"post,omitempty" yaml:"post,omitempty"`
	Put    *OpenAPIOperation `json:"put,omitempty" yaml:"put,omitempty"`
	Delete *OpenAPIOperation `json:"delete,omitempty" yaml:"delete,omitempty"`
}

type OpenAPIOperation struct {
	Summary     string                     `json:"summary,omitempty" yaml:"summary,omitempty"`
	Description string                     `json:"description,omitempty" yaml:"description,omitempty"`
	Parameters  []OpenAPIParameter         `json:"parameters,omitempty" yaml:"parameters,omitempty"`
	RequestBody *OpenAPIRequestBody        `json:"requestBody,omitempty" yaml:"requestBody,omitempty"`
	Responses   map[string]OpenAPIResponse `json:"responses" yaml:"responses"`
	Tags        []string                   `json:"tags,omitempty" yaml:"tags,omitempty"`
	OperationID string                     `json:"operationId,omitempty" yaml:"operationId,omitempty"`
}

type OpenAPIParameter struct {
	Name        string         `json:"name" yaml:"name"`
	In          string         `json:"in" yaml:"in"`
	Description string         `json:"description,omitempty" yaml:"description,omitempty"`
	Required    bool           `json:"required,omitempty" yaml:"required,omitempty"`
	Schema      *OpenAPISchema `json:"schema,omitempty" yaml:"schema,omitempty"`
}

type OpenAPIRequestBody struct {
	Description string                      `json:"description,omitempty" yaml:"description,omitempty"`
	Content     map[string]OpenAPIMediaType `json:"content" yaml:"content"`
	Required    bool                        `json:"required,omitempty" yaml:"required,omitempty"`
}

type OpenAPIResponse struct {
	Description string                      `json:"description" yaml:"description"`
	Content     map[string]OpenAPIMediaType `json:"content,omitempty" yaml:"content,omitempty"`
}

type OpenAPIMediaType struct {
	Schema *OpenAPISchema `json:"schema,omitempty" yaml:"schema,omitempty"`
}

type OpenAPISchema struct {
	Type                 string                    `json:"type,omitempty" yaml:"type,omitempty"`
	Properties           map[string]*OpenAPISchema `json:"properties,omitempty" yaml:"properties,omitempty"`
	Items                *OpenAPISchema            `json:"items,omitempty" yaml:"items,omitempty"`
	Required             []string                  `json:"required,omitempty" yaml:"required,omitempty"`
	Format               string                    `json:"format,omitempty" yaml:"format,omitempty"`
	Example              interface{}               `json:"example,omitempty" yaml:"example,omitempty"`
	Description          string                    `json:"description,omitempty" yaml:"description,omitempty"`
	Ref                  string                    `json:"$ref,omitempty" yaml:"$ref,omitempty"`
	AdditionalProperties interface{}               `json:"additionalProperties,omitempty" yaml:"additionalProperties,omitempty"`
}

type OpenAPIComponents struct {
	Schemas map[string]*OpenAPISchema `json:"schemas,omitempty" yaml:"schemas,omitempty"`
}

// SchemaManager handles OpenAPI schema generation, validation, and assertion
type SchemaManager struct {
	schemaPath string
	spec       *OpenAPISpec
}

// NewSchemaManager creates a new schema manager
func NewSchemaManager(schemaPath string) *SchemaManager {
	return &SchemaManager{
		schemaPath: schemaPath,
		spec:       initializeOpenAPISpec(),
	}
}

// initializeOpenAPISpec creates a basic OpenAPI spec
func initializeOpenAPISpec() *OpenAPISpec {
	return &OpenAPISpec{
		OpenAPI: "3.0.3",
		Info: OpenAPIInfo{
			Title:       "Go API",
			Version:     "1.0.0",
			Description: "Auto-generated OpenAPI specification for Go API",
		},
		Servers: []OpenAPIServer{
			{
				URL:         "http://localhost:8081",
				Description: "Development server",
			},
		},
		Paths: make(map[string]OpenAPIPath),
		Components: &OpenAPIComponents{
			Schemas: make(map[string]*OpenAPISchema),
		},
	}
}

// LoadExistingSchema loads existing schema from file
func (sm *SchemaManager) LoadExistingSchema() error {
	if _, err := os.Stat(sm.schemaPath); os.IsNotExist(err) {
		return nil // No existing schema, start fresh
	}

	data, err := os.ReadFile(sm.schemaPath)
	if err != nil {
		return fmt.Errorf("failed to read schema file: %v", err)
	}

	if err := yaml.Unmarshal(data, sm.spec); err != nil {
		return fmt.Errorf("failed to unmarshal schema: %v", err)
	}

	return nil
}

// SaveSchema saves the current schema to file
func (sm *SchemaManager) SaveSchema() error {
	// Ensure directory exists
	dir := filepath.Dir(sm.schemaPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %v", err)
	}

	data, err := yaml.Marshal(sm.spec)
	if err != nil {
		return fmt.Errorf("failed to marshal schema: %v", err)
	}

	if err := os.WriteFile(sm.schemaPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write schema file: %v", err)
	}

	return nil
}

// GenerateSchemaFromRequest analyzes HTTP request and response to generate/update OpenAPI schema
func (sm *SchemaManager) GenerateSchemaFromRequest(method, path string, reqBody []byte, respCode int, respBody []byte, headers map[string]string) error {
	// Load existing schema first
	existingSchema := &OpenAPISpec{}
	hasExistingSchema := false
	if err := sm.LoadExistingSchema(); err != nil {
		log.Printf("Error loading existing schema: %v, creating new one", err)
	} else if len(sm.spec.Paths) > 0 {
		// Only consider it an existing schema if it has paths
		// Make a deep copy of existing schema for comparison
		existingSchemaBytes, _ := yaml.Marshal(sm.spec)
		yaml.Unmarshal(existingSchemaBytes, existingSchema)
		hasExistingSchema = true
		
		// Check if this specific path exists in the schema
		normalizedPath := sm.normalizePath(path)
		if _, pathExists := sm.spec.Paths[normalizedPath]; pathExists {
			// Path exists, check for violations before updating schema
			violations := sm.AssertSchema(method, path, respCode, respBody)
			if len(violations) > 0 {
				// Don't update schema if there are violations
				log.Printf("%sVIOLATION DETECTED: Schema will NOT be updated due to violations%s", ColorRed, ColorReset)
				return nil
			}
			
			// Also check for structural violations by comparing what the new schema would be
			if sm.hasStructuralViolations(method, path, respBody, existingSchema) {
				log.Printf("%sSTRUCTURAL VIOLATION DETECTED: Schema will NOT be updated%s", ColorRed, ColorReset)
				return nil
			}
		} else {
			log.Printf("Info: Adding new path %s to existing schema", normalizedPath)
		}
	} else {
		log.Printf("Info: No existing schema paths found, creating new schema")
	}

	// Normalize path (remove query parameters and handle path parameters)
	normalizedPath := sm.normalizePath(path)

	// Get or create path object
	pathObj, exists := sm.spec.Paths[normalizedPath]
	if !exists {
		pathObj = OpenAPIPath{}
	}

	// Create operation
	operation := &OpenAPIOperation{
		Summary:     fmt.Sprintf("%s %s", strings.ToUpper(method), normalizedPath),
		Description: fmt.Sprintf("Auto-generated operation for %s %s", strings.ToUpper(method), normalizedPath),
		Responses:   make(map[string]OpenAPIResponse),
		OperationID: sm.generateOperationID(method, normalizedPath),
	}

	// Add path parameters
	if pathParams := sm.extractPathParameters(normalizedPath); len(pathParams) > 0 {
		for _, param := range pathParams {
			operation.Parameters = append(operation.Parameters, OpenAPIParameter{
				Name:        param,
				In:          "path",
				Description: fmt.Sprintf("ID of the %s", param),
				Required:    true,
				Schema: &OpenAPISchema{
					Type: "integer",
				},
			})
		}
	}

	// Add request body schema if present
	if len(reqBody) > 0 && (method == "POST" || method == "PUT") {
		schema := sm.generateSchemaFromJSON(reqBody)
		operation.RequestBody = &OpenAPIRequestBody{
			Description: "Request body",
			Required:    true,
			Content: map[string]OpenAPIMediaType{
				"application/json": {
					Schema: schema,
				},
			},
		}
	}

	// Add response schema
	responseDesc := http.StatusText(respCode)
	if responseDesc == "" {
		responseDesc = fmt.Sprintf("Response with status %d", respCode)
	}

	response := OpenAPIResponse{
		Description: responseDesc,
	}

	if len(respBody) > 0 {
		schema := sm.generateSchemaFromJSON(respBody)
		response.Content = map[string]OpenAPIMediaType{
			"application/json": {
				Schema: schema,
			},
		}
	}

	operation.Responses[fmt.Sprintf("%d", respCode)] = response

	// Assign operation to the correct method
	switch strings.ToUpper(method) {
	case "GET":
		pathObj.Get = operation
	case "POST":
		pathObj.Post = operation
	case "PUT":
		pathObj.Put = operation
	case "DELETE":
		pathObj.Delete = operation
	}

	// Update paths in spec
	sm.spec.Paths[normalizedPath] = pathObj

	// Compare schemas and log changes if we had an existing schema
	if hasExistingSchema {
		sm.compareAndLogSchemaChanges(existingSchema, sm.spec, method, normalizedPath, respCode)
	}

	// Save the updated schema
	return sm.SaveSchema()
}

// AssertSchema validates response against existing schema and logs differences
func (sm *SchemaManager) AssertSchema(method, path string, respCode int, respBody []byte) []string {
	var violations []string

	// Load existing schema
	if err := sm.LoadExistingSchema(); err != nil {
		log.Printf("Info: No existing schema to validate against: %v", err)
		return violations // No violations if no schema exists
	}

	// Check if schema has any paths (empty schema means no validation needed)
	if len(sm.spec.Paths) == 0 {
		log.Printf("Info: Schema exists but has no paths, skipping validation")
		return violations
	}

	normalizedPath := sm.normalizePath(path)
	pathObj, exists := sm.spec.Paths[normalizedPath]
	if !exists {
		violations = append(violations, fmt.Sprintf("Path %s not found in schema", normalizedPath))
		return violations
	}

	var operation *OpenAPIOperation
	switch strings.ToUpper(method) {
	case "GET":
		operation = pathObj.Get
	case "POST":
		operation = pathObj.Post
	case "PUT":
		operation = pathObj.Put
	case "DELETE":
		operation = pathObj.Delete
	}

	if operation == nil {
		violations = append(violations, fmt.Sprintf("Operation %s not found for path %s", method, normalizedPath))
		return violations
	}

	// Check if response code exists in schema
	responseKey := fmt.Sprintf("%d", respCode)
	expectedResponse, exists := operation.Responses[responseKey]
	if !exists {
		// For error responses (4xx, 5xx), be more lenient
		if respCode >= 400 {
			log.Printf("%sINFO: Error response code %d not yet documented in schema for %s %s (this is normal for error cases)%s", ColorYellow, respCode, method, normalizedPath, ColorReset)
			return violations // Don't treat undocumented error responses as violations
		}
		violations = append(violations, fmt.Sprintf("Response code %d not found in schema for %s %s", respCode, method, normalizedPath))
		return violations
	}

	// Validate response body if schema exists
	if len(respBody) > 0 && expectedResponse.Content != nil {
		if mediaType, exists := expectedResponse.Content["application/json"]; exists && mediaType.Schema != nil {
			if schemaViolations := sm.validateJSONAgainstSchema(respBody, mediaType.Schema); len(schemaViolations) > 0 {
				violations = append(violations, schemaViolations...)
			}
		}
	} else if len(respBody) > 0 && expectedResponse.Content == nil {
		// If there's a response body but no content schema defined, and it's an error response, that's okay
		if respCode >= 400 {
			log.Printf("%sINFO: Error response has body but no schema defined (this is normal for error responses)%s", ColorYellow, ColorReset)
		}
	}

	return violations
}

// normalizePath converts actual paths to OpenAPI path format
func (sm *SchemaManager) normalizePath(path string) string {
	// Remove query parameters
	if idx := strings.Index(path, "?"); idx != -1 {
		path = path[:idx]
	}

	// Convert path parameters to OpenAPI format
	// e.g., /users/123 -> /users/{id}
	if strings.Contains(path, "/users/") && len(strings.Split(path, "/")) > 2 {
		parts := strings.Split(path, "/")
		if len(parts) >= 3 && parts[2] != "" {
			// Check if it's a number (ID)
			if _, err := strconv.Atoi(parts[2]); err == nil {
				return "/users/{id}"
			}
		}
	}

	if strings.Contains(path, "/products/") && len(strings.Split(path, "/")) > 2 {
		parts := strings.Split(path, "/")
		if len(parts) >= 3 && parts[2] != "" {
			if _, err := strconv.Atoi(parts[2]); err == nil {
				return "/products/{id}"
			}
		}
	}

	// Note: Removed orders path handling to keep only 5 essential routes

	return path
}

// extractPathParameters extracts parameter names from path
func (sm *SchemaManager) extractPathParameters(path string) []string {
	var params []string
	if strings.Contains(path, "{id}") {
		params = append(params, "id")
	}
	return params
}

// generateOperationID creates a unique operation ID
func (sm *SchemaManager) generateOperationID(method, path string) string {
	path = strings.ReplaceAll(path, "/", "_")
	path = strings.ReplaceAll(path, "{", "")
	path = strings.ReplaceAll(path, "}", "")
	if path == "" || path == "_" {
		path = "root"
	}
	return fmt.Sprintf("%s%s", strings.ToLower(method), strings.ReplaceAll(path, "_", ""))
}

// generateSchemaFromJSON creates OpenAPI schema from JSON data
func (sm *SchemaManager) generateSchemaFromJSON(jsonData []byte) *OpenAPISchema {
	var data interface{}
	if err := json.Unmarshal(jsonData, &data); err != nil {
		return &OpenAPISchema{Type: "string"} // Fallback
	}

	return sm.generateSchemaFromValue(data)
}

// generateSchemaFromValue creates schema from Go value
func (sm *SchemaManager) generateSchemaFromValue(value interface{}) *OpenAPISchema {
	if value == nil {
		return &OpenAPISchema{Type: "null"}
	}

	switch v := value.(type) {
	case bool:
		return &OpenAPISchema{Type: "boolean", Example: v}
	case float64:
		// Check if it's an integer
		if v == float64(int64(v)) {
			return &OpenAPISchema{Type: "integer", Example: int64(v)}
		}
		return &OpenAPISchema{Type: "number", Example: v}
	case string:
		schema := &OpenAPISchema{Type: "string", Example: v}
		// Check for common formats
		if sm.isEmailFormat(v) {
			schema.Format = "email"
		} else if sm.isDateTimeFormat(v) {
			schema.Format = "date-time"
		}
		return schema
	case []interface{}:
		if len(v) > 0 {
			return &OpenAPISchema{
				Type:  "array",
				Items: sm.generateSchemaFromValue(v[0]),
			}
		}
		return &OpenAPISchema{Type: "array"}
	case map[string]interface{}:
		schema := &OpenAPISchema{
			Type:       "object",
			Properties: make(map[string]*OpenAPISchema),
		}

		var required []string
		for key, val := range v {
			schema.Properties[key] = sm.generateSchemaFromValue(val)
			if val != nil {
				required = append(required, key)
			}
		}

		sort.Strings(required)
		schema.Required = required
		return schema
	default:
		return &OpenAPISchema{Type: "string"}
	}
}

// validateJSONAgainstSchema validates JSON data against OpenAPI schema
func (sm *SchemaManager) validateJSONAgainstSchema(jsonData []byte, schema *OpenAPISchema) []string {
	var violations []string
	var data interface{}

	// Check if the response is actually JSON
	if len(jsonData) == 0 {
		return violations // Empty response is okay
	}

	// Try to parse as JSON
	if err := json.Unmarshal(jsonData, &data); err != nil {
		// If it's not valid JSON, check if it's a plain text error response
		responseText := strings.TrimSpace(string(jsonData))
		if sm.isPlainTextErrorResponse(responseText) {
			log.Printf("%sINFO: Plain text error response detected: %s (skipping JSON validation)%s", ColorYellow, responseText, ColorReset)
			return violations // Don't treat plain text error responses as violations
		}
		violations = append(violations, fmt.Sprintf("Invalid JSON: %v", err))
		return violations
	}

	violations = append(violations, sm.validateValueAgainstSchema(data, schema, "")...)
	return violations
}

// isPlainTextErrorResponse checks if the response is a known plain text error
func (sm *SchemaManager) isPlainTextErrorResponse(text string) bool {
	commonErrorMessages := []string{
		"User not found",
		"Product not found",
		"Method not allowed",
		"Invalid user ID",
		"Invalid product ID",
		"Error reading request body",
		"Invalid JSON format",
	}

	for _, errorMsg := range commonErrorMessages {
		if strings.Contains(text, errorMsg) {
			return true
		}
	}

	// Also check for HTTP status text patterns
	if strings.Contains(text, "not found") ||
		strings.Contains(text, "not allowed") ||
		strings.Contains(text, "bad request") ||
		strings.Contains(text, "invalid") {
		return true
	}

	return false
}

// validateValueAgainstSchema recursively validates a value against schema
func (sm *SchemaManager) validateValueAgainstSchema(value interface{}, schema *OpenAPISchema, path string) []string {
	var violations []string

	if schema == nil {
		return violations
	}

	actualType := sm.getJSONType(value)

	// Type validation
	if schema.Type != "" && schema.Type != actualType {
		// Allow some flexibility for numbers
		if !(schema.Type == "number" && actualType == "integer") &&
			!(schema.Type == "integer" && actualType == "number") {
			violations = append(violations, fmt.Sprintf("Type mismatch at %s: expected %s, got %s", path, schema.Type, actualType))
		}
	}

	// Object validation
	if actualType == "object" && value != nil {
		objMap, ok := value.(map[string]interface{})
		if !ok {
			violations = append(violations, fmt.Sprintf("Expected object at %s", path))
			return violations
		}

		// Check for additional properties (new fields)
		if schema.Properties != nil {
			for key := range objMap {
				if _, exists := schema.Properties[key]; !exists {
					log.Printf("%sINFO: New property '%s' found at %s (not a violation, just logging)%s", ColorBlue, key, path, ColorReset)
				}
			}
		}

		// Validate existing properties and check for missing required fields
		if schema.Properties != nil {
			for propName, propSchema := range schema.Properties {
				propPath := path + "." + propName
				if path == "" {
					propPath = propName
				}

				if propValue, exists := objMap[propName]; exists {
					violations = append(violations, sm.validateValueAgainstSchema(propValue, propSchema, propPath)...)
				} else {
					// If a field exists in the schema, its absence is a violation
					violations = append(violations, fmt.Sprintf("Field '%s' expected but missing from response at %s", propName, path))
				}
			}
		}
	}

	// Array validation
	if actualType == "array" && value != nil {
		arr, ok := value.([]interface{})
		if !ok {
			violations = append(violations, fmt.Sprintf("Expected array at %s", path))
			return violations
		}

		if schema.Items != nil {
			for i, item := range arr {
				itemPath := fmt.Sprintf("%s[%d]", path, i)
				violations = append(violations, sm.validateValueAgainstSchema(item, schema.Items, itemPath)...)
			}
		}
	}

	return violations
}

// getJSONType returns the JSON type of a Go value
func (sm *SchemaManager) getJSONType(value interface{}) string {
	if value == nil {
		return "null"
	}

	switch val := value.(type) {
	case bool:
		return "boolean"
	case float64:
		// In JSON, all numbers are float64, but we need to distinguish int vs float
		if val == float64(int64(val)) {
			return "integer"
		}
		return "number"
	case string:
		return "string"
	case []interface{}:
		return "array"
	case map[string]interface{}:
		return "object"
	default:
		return "unknown"
	}
}

// isEmailFormat checks if string looks like an email
func (sm *SchemaManager) isEmailFormat(s string) bool {
	return strings.Contains(s, "@") && strings.Contains(s, ".")
}

// isDateTimeFormat checks if string looks like a datetime
func (sm *SchemaManager) isDateTimeFormat(s string) bool {
	_, err := time.Parse(time.RFC3339, s)
	return err == nil
}

// isInRequiredList checks if a field is in the required list
func (sm *SchemaManager) isInRequiredList(fieldName string, required []string) bool {
	for _, req := range required {
		if req == fieldName {
			return true
		}
	}
	return false
}

// compareAndLogSchemaChanges compares old vs new schema and logs changes
func (sm *SchemaManager) compareAndLogSchemaChanges(oldSpec, newSpec *OpenAPISpec, method, path string, respCode int) {
	responseKey := fmt.Sprintf("%d", respCode)

	// Get old and new operation schemas
	oldPathObj, oldExists := oldSpec.Paths[path]
	newPathObj, newExists := newSpec.Paths[path]

	if !oldExists {
		log.Printf("%sSCHEMA UPDATE: New path %s added to schema%s", ColorBlue, path, ColorReset)
		return
	}

	if !newExists {
		log.Printf("%sSCHEMA VIOLATION: Path %s removed from schema%s", ColorRed, path, ColorReset)
		return
	}

	// Get the specific operation
	var oldOp, newOp *OpenAPIOperation
	switch strings.ToUpper(method) {
	case "GET":
		oldOp = oldPathObj.Get
		newOp = newPathObj.Get
	case "POST":
		oldOp = oldPathObj.Post
		newOp = newPathObj.Post
	case "PUT":
		oldOp = oldPathObj.Put
		newOp = newPathObj.Put
	case "DELETE":
		oldOp = oldPathObj.Delete
		newOp = newPathObj.Delete
	}

	if oldOp == nil {
		log.Printf("%sSCHEMA UPDATE: New operation %s %s added to schema%s", ColorBlue, method, path, ColorReset)
		return
	}

	if newOp == nil {
		log.Printf("%sSCHEMA VIOLATION: Operation %s %s removed from schema%s", ColorRed, method, path, ColorReset)
		return
	}

	// Compare response schemas
	oldResponse, oldRespExists := oldOp.Responses[responseKey]
	newResponse, newRespExists := newOp.Responses[responseKey]

	if !oldRespExists {
		log.Printf("%sSCHEMA UPDATE: New response code %s added for %s %s%s", ColorBlue, responseKey, method, path, ColorReset)
		return
	}

	if !newRespExists {
		log.Printf("%sSCHEMA VIOLATION: Response code %s removed for %s %s%s", ColorRed, responseKey, method, path, ColorReset)
		return
	}

	// Compare actual schema properties
	if oldResponse.Content != nil && newResponse.Content != nil {
		oldMediaType, oldHasJSON := oldResponse.Content["application/json"]
		newMediaType, newHasJSON := newResponse.Content["application/json"]

		if oldHasJSON && newHasJSON && oldMediaType.Schema != nil && newMediaType.Schema != nil {
			sm.compareSchemaProperties(oldMediaType.Schema, newMediaType.Schema, method, path, "")
		}
	}
}

// hasStructuralViolations checks if the new response would create structural violations
func (sm *SchemaManager) hasStructuralViolations(method, path string, respBody []byte, existingSpec *OpenAPISpec) bool {
	// Create a temporary new schema from the response
	tempSpec := &OpenAPISpec{}
	existingSchemaBytes, _ := yaml.Marshal(existingSpec)
	yaml.Unmarshal(existingSchemaBytes, tempSpec)
	
	normalizedPath := sm.normalizePath(path)
	
	// Generate what the new schema would look like
	if len(respBody) > 0 {
		newSchema := sm.generateSchemaFromJSON(respBody)
		
		// Get existing schema for this endpoint
		if pathObj, exists := existingSpec.Paths[normalizedPath]; exists {
			var existingOp *OpenAPIOperation
			switch strings.ToUpper(method) {
			case "GET":
				existingOp = pathObj.Get
			case "POST":
				existingOp = pathObj.Post
			case "PUT":
				existingOp = pathObj.Put
			case "DELETE":
				existingOp = pathObj.Delete
			}
			
			if existingOp != nil {
				if existingResp, exists := existingOp.Responses["200"]; exists {
					if existingResp.Content != nil {
						if mediaType, exists := existingResp.Content["application/json"]; exists && mediaType.Schema != nil {
							// Check for field removals or type changes
							return sm.detectViolations(mediaType.Schema, newSchema, method, normalizedPath, "")
						}
					}
				}
			}
		}
	}
	
	return false
}

// detectViolations checks for breaking changes between old and new schemas
func (sm *SchemaManager) detectViolations(oldSchema, newSchema *OpenAPISchema, method, path, propPath string) bool {
	if oldSchema == nil || newSchema == nil {
		return false
	}
	
	// Check for type changes
	if oldSchema.Type != "" && newSchema.Type != "" && oldSchema.Type != newSchema.Type {
		location := fmt.Sprintf("%s %s", method, path)
		if propPath != "" {
			location += fmt.Sprintf(" field '%s'", propPath)
		}
		log.Printf("%sSCHEMA VIOLATION: Type changed from %s to %s in %s%s", ColorRed, oldSchema.Type, newSchema.Type, location, ColorReset)
		return true
	}
	
	// Check for removed fields in objects
	if oldSchema.Type == "object" && newSchema.Type == "object" {
		if oldSchema.Properties != nil && newSchema.Properties != nil {
			for oldProp := range oldSchema.Properties {
				if _, exists := newSchema.Properties[oldProp]; !exists {
					location := fmt.Sprintf("%s %s", method, path)
					if propPath != "" {
						location += fmt.Sprintf(" in %s", propPath)
					}
					log.Printf("%sSCHEMA VIOLATION: Field '%s' removed from %s%s", ColorRed, oldProp, location, ColorReset)
					return true
				}
			}
			
			// Recursively check existing properties for violations
			for propName, oldPropSchema := range oldSchema.Properties {
				if newPropSchema, exists := newSchema.Properties[propName]; exists {
					currentPath := propName
					if propPath != "" {
						currentPath = propPath + "." + propName
					}
					if sm.detectViolations(oldPropSchema, newPropSchema, method, path, currentPath) {
						return true
					}
				}
			}
		}
	}
	
	// Check array items
	if oldSchema.Type == "array" && newSchema.Type == "array" {
		if oldSchema.Items != nil && newSchema.Items != nil {
			if sm.detectViolations(oldSchema.Items, newSchema.Items, method, path, propPath+"[]") {
				return true
			}
		}
	}
	
	return false
}

// compareSchemaProperties compares schema properties and logs differences (only updates, violations handled elsewhere)
func (sm *SchemaManager) compareSchemaProperties(oldSchema, newSchema *OpenAPISchema, method, path, propPath string) {
	if oldSchema == nil || newSchema == nil {
		return
	}

	// Only log additions and updates, not violations (those are handled in detectViolations)
	if oldSchema.Type == "object" && newSchema.Type == "object" {
		if oldSchema.Properties != nil && newSchema.Properties != nil {
			// Check for added properties
			for newProp, newPropSchema := range newSchema.Properties {
				location := fmt.Sprintf("%s %s", method, path)
				currentPath := newProp
				if propPath != "" {
					location += fmt.Sprintf(" in %s", propPath)
					currentPath = propPath + "." + newProp
				}

				if oldPropSchema, exists := oldSchema.Properties[newProp]; exists {
					// Property exists in both - check for changes recursively
					sm.compareSchemaProperties(oldPropSchema, newPropSchema, method, path, currentPath)
				} else {
					// New property added
					log.Printf("%sSCHEMA UPDATE: New field '%s' added to %s%s", ColorBlue, newProp, location, ColorReset)
				}
			}
		}
	}

	// Compare array items
	if oldSchema.Type == "array" && newSchema.Type == "array" {
		if oldSchema.Items != nil && newSchema.Items != nil {
			sm.compareSchemaProperties(oldSchema.Items, newSchema.Items, method, path, propPath+"[]")
		}
	}
}

// APIClient represents a client for making API calls with schema generation
type APIClient struct {
	BaseURL       string
	HTTPClient    *http.Client
	SchemaManager *SchemaManager
}

// NewAPIClient creates a new API client
func NewAPIClient(baseURL string, schemaPath string) *APIClient {
	return &APIClient{
		BaseURL:       baseURL,
		HTTPClient:    &http.Client{Timeout: 30 * time.Second},
		SchemaManager: NewSchemaManager(schemaPath),
	}
}

// APIResponse represents a generic API response
type APIResponse struct {
	StatusCode int
	Body       []byte
	Headers    map[string]string
}

// makeRequest makes an HTTP request and handles schema generation/validation
func (c *APIClient) makeRequest(method, path string, body interface{}) (*APIResponse, error) {
	url := c.BaseURL + path

	var reqBody []byte
	var err error

	if body != nil {
		reqBody, err = json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %v", err)
		}
	}

	req, err := http.NewRequest(method, url, bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	log.Printf("Making %s request to %s", method, path)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}

	// Capture response headers
	headers := make(map[string]string)
	for key, values := range resp.Header {
		if len(values) > 0 {
			headers[key] = values[0]
		}
	}

	response := &APIResponse{
		StatusCode: resp.StatusCode,
		Body:       respBody,
		Headers:    headers,
	}

	// Generate/update schema
	log.Printf("Generating schema for %s %s", method, path)
	if err := c.SchemaManager.GenerateSchemaFromRequest(method, path, reqBody, resp.StatusCode, respBody, headers); err != nil {
		log.Printf("Error generating schema: %v", err)
	}

	// Assert schema (validate response)
	log.Printf("Validating response against schema for %s %s", method, path)
	violations := c.SchemaManager.AssertSchema(method, path, resp.StatusCode, respBody)
	if len(violations) > 0 {
		log.Printf("%s=== SCHEMA VIOLATIONS DETECTED ===%s", ColorRed, ColorReset)
		for _, violation := range violations {
			log.Printf("%sVIOLATION: %s%s", ColorRed, violation, ColorReset)
		}
		log.Printf("%s=== END VIOLATIONS ===%s", ColorRed, ColorReset)
	} else {
		log.Printf("%s✓ Schema validation passed for %s %s%s", ColorGreen, method, path, ColorReset)
	}

	return response, nil
}

// GET method
func (c *APIClient) Get(path string) (*APIResponse, error) {
	return c.makeRequest("GET", path, nil)
}

// POST method
func (c *APIClient) Post(path string, body interface{}) (*APIResponse, error) {
	return c.makeRequest("POST", path, body)
}

// PUT method
func (c *APIClient) Put(path string, body interface{}) (*APIResponse, error) {
	return c.makeRequest("PUT", path, body)
}

// DELETE method
func (c *APIClient) Delete(path string) (*APIResponse, error) {
	return c.makeRequest("DELETE", path, nil)
}

// Health check
func (c *APIClient) HealthCheck() (*APIResponse, error) {
	return c.Get("/health")
}

// Note: Removed stats endpoint to keep only 5 essential routes

// User operations
func (c *APIClient) GetUsers() (*APIResponse, error) {
	return c.Get("/users")
}

func (c *APIClient) GetUser(id int) (*APIResponse, error) {
	return c.Get(fmt.Sprintf("/users/%d", id))
}

func (c *APIClient) CreateUser(user map[string]interface{}) (*APIResponse, error) {
	return c.Post("/users", user)
}

func (c *APIClient) UpdateUser(id int, user map[string]interface{}) (*APIResponse, error) {
	return c.Put(fmt.Sprintf("/users/%d", id), user)
}

func (c *APIClient) DeleteUser(id int) (*APIResponse, error) {
	return c.Delete(fmt.Sprintf("/users/%d", id))
}

// Product operations
func (c *APIClient) GetProducts() (*APIResponse, error) {
	return c.Get("/products")
}

func (c *APIClient) GetProduct(id int) (*APIResponse, error) {
	return c.Get(fmt.Sprintf("/products/%d", id))
}

func (c *APIClient) CreateProduct(product map[string]interface{}) (*APIResponse, error) {
	return c.Post("/products", product)
}

func (c *APIClient) UpdateProduct(id int, product map[string]interface{}) (*APIResponse, error) {
	return c.Put(fmt.Sprintf("/products/%d", id), product)
}

func (c *APIClient) DeleteProduct(id int) (*APIResponse, error) {
	return c.Delete(fmt.Sprintf("/products/%d", id))
}

// Note: Removed order operations to keep only 5 essential routes

// PrintResponse prints a formatted API response
func (c *APIClient) PrintResponse(resp *APIResponse, err error) {
	if err != nil {
		log.Printf("Error: %v", err)
		return
	}

	log.Printf("Status: %d", resp.StatusCode)

	if len(resp.Body) > 0 {
		var prettyJSON bytes.Buffer
		if err := json.Indent(&prettyJSON, resp.Body, "", "  "); err == nil {
			log.Printf("Response:\n%s", prettyJSON.String())
		} else {
			log.Printf("Response: %s", string(resp.Body))
		}
	}
}

// Demonstration functions for testing schema evolution and assertions

// DemoBasicOperations demonstrates basic CRUD operations
func (c *APIClient) DemoBasicOperations() {
	log.Println("\n=== DEMO: Basic Operations (5 Routes) ===")

	// Health check
	log.Println("\n--- Health Check ---")
	c.PrintResponse(c.HealthCheck())

	// Get all users
	log.Println("\n--- Get All Users ---")
	c.PrintResponse(c.GetUsers())

	// Get specific user
	log.Println("\n--- Get User by ID ---")
	c.PrintResponse(c.GetUser(1))

	// Get all products
	log.Println("\n--- Get All Products ---")
	c.PrintResponse(c.GetProducts())

	// Get specific product
	log.Println("\n--- Get Product by ID ---")
	c.PrintResponse(c.GetProduct(1))
}

// DemoSchemaEvolution demonstrates schema evolution (adding new fields)
func (c *APIClient) DemoSchemaEvolution() {
	log.Println("\n=== DEMO: Schema Evolution ===")

	// First, create a user with basic fields (existing schema)
	log.Println("\n--- Creating User with Basic Fields ---")
	basicUser := map[string]interface{}{
		"name":  "John Doe",
		"email": "john@example.com",
	}
	resp, _ := c.CreateUser(basicUser)
	var user map[string]interface{}
	json.Unmarshal(resp.Body, &user)
	userID := int(user["id"].(float64))

	// Now update the user with additional fields (schema evolution)
	log.Println("\n--- Updating User with Additional Fields (Schema Evolution) ---")
	evolvedUser := map[string]interface{}{
		"name":       "John Doe Updated",
		"email":      "john.updated@example.com",
		"age":        30,
		"phone":      "+1-555-0123",
		"department": "Engineering", // New field not in original schema
		"salary":     75000,         // Another new field
	}
	c.PrintResponse(c.UpdateUser(userID, evolvedUser))

	// Create a product with additional fields
	log.Println("\n--- Creating Product with Extended Fields ---")
	evolvedProduct := map[string]interface{}{
		"name":        "Advanced Laptop",
		"description": "High-performance laptop with extended features",
		"price":       1299.99,
		"category":    "Electronics",
		"in_stock":    true,
		"brand":       "TechCorp", // New field
		"warranty":    "2 years",  // New field
		"weight":      2.5,        // New field
	}
	c.PrintResponse(c.CreateProduct(evolvedProduct))
}

// DemoFailingAssertion demonstrates scenarios that should trigger assertion failures
func (c *APIClient) DemoFailingAssertion() {
	log.Println("\n=== DEMO: Failing Assertions ===")

	// Try to get a non-existent user (should return 404, but schema might expect 200)
	log.Println("\n--- Attempting to Get Non-existent User ---")
	c.PrintResponse(c.GetUser(99999))

	// Try to get a non-existent product
	log.Println("\n--- Attempting to Get Non-existent Product ---")
	c.PrintResponse(c.GetProduct(99999))

	// Try to update a non-existent user
	log.Println("\n--- Attempting to Update Non-existent User ---")
	invalidUser := map[string]interface{}{
		"name":  "Non-existent User",
		"email": "nonexistent@example.com",
	}
	c.PrintResponse(c.UpdateUser(99999, invalidUser))

	// Try to delete a non-existent product
	log.Println("\n--- Attempting to Delete Non-existent Product ---")
	c.PrintResponse(c.DeleteProduct(99999))
}

// DemoSchemaViolations demonstrates actual schema violations by testing against a modified server
func (c *APIClient) DemoSchemaViolations() {
	log.Println("\n=== DEMO: Schema Violations ===")
	log.Println("This tests actual schema mismatches when server changes response structure")

	// First, generate a schema with the current server response
	log.Println("\n--- Step 1: Generating Initial Schema ---")
	c.PrintResponse(c.HealthCheck())

	log.Println("\n--- Step 2: Now restart server with -violate flag to see violations ---")
	log.Println("In another terminal, restart server with: go run cmd/server/main.go -violate")
	log.Println("Then test again to see schema violations")

	// Test again to potentially catch violations
	log.Println("\n--- Step 3: Testing Against Modified Server ---")
	c.PrintResponse(c.HealthCheck())
}

// DemoCompleteScenario runs a complete demonstration
func (c *APIClient) DemoCompleteScenario() {
	log.Println("\n🚀 Starting Complete API Schema Demo")
	log.Println("📝 This demo will:")
	log.Println("   1. Generate initial schemas for all endpoints")
	log.Println("   2. Demonstrate schema evolution with new fields")
	log.Println("   3. Show assertion failures for error cases")
	log.Println("   4. Validate all responses against generated schemas")

	c.DemoBasicOperations()
	c.DemoSchemaEvolution()
	c.DemoFailingAssertion()

	log.Println("\n✅ Demo completed! Check 'schema/api.yml' for the generated OpenAPI specification.")
	log.Println("📋 Review the logs above for schema generation, evolution, and assertion results.")
}

// RunInteractiveDemo provides an interactive menu for testing
func (c *APIClient) RunInteractiveDemo() {
	for {
		fmt.Println("\n=== API Client Interactive Demo ===")
		fmt.Println("1. Health Check")
		fmt.Println("2. Get All Users")
		fmt.Println("3. Create New User")
		fmt.Println("4. Get All Products")
		fmt.Println("5. Create New Product")
		fmt.Println("6. Get Product by ID")
		fmt.Println("7. Get User by ID")
		fmt.Println("8. Demo Schema Evolution")
		fmt.Println("9. Demo Failing Assertions")
		fmt.Println("10. Run Complete Demo")
		fmt.Println("0. Exit")
		fmt.Print("Choose an option: ")

		var choice int
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			c.PrintResponse(c.HealthCheck())
		case 2:
			c.PrintResponse(c.GetUsers())
		case 3:
			fmt.Print("Enter name: ")
			var name string
			fmt.Scanln(&name)
			fmt.Print("Enter email: ")
			var email string
			fmt.Scanln(&email)
			user := map[string]interface{}{"name": name, "email": email}
			c.PrintResponse(c.CreateUser(user))
		case 4:
			c.PrintResponse(c.GetProducts())
		case 5:
			fmt.Print("Enter product name: ")
			var name string
			fmt.Scanln(&name)
			fmt.Print("Enter price: ")
			var price float64
			fmt.Scanln(&price)
			product := map[string]interface{}{
				"name":        name,
				"price":       price,
				"description": "Created via interactive demo",
				"category":    "Demo",
				"in_stock":    true,
			}
			c.PrintResponse(c.CreateProduct(product))
		case 6:
			fmt.Print("Enter product ID to get: ")
			var productID int
			fmt.Scanln(&productID)
			c.PrintResponse(c.GetProduct(productID))
		case 7:
			fmt.Print("Enter user ID to get: ")
			var userID int
			fmt.Scanln(&userID)
			c.PrintResponse(c.GetUser(userID))
		case 8:
			c.DemoSchemaEvolution()
		case 9:
			c.DemoFailingAssertion()
		case 10:
			c.DemoCompleteScenario()
		case 0:
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid option, please try again.")
		}
	}
}

func main() {
	var mode = flag.String("mode", "interactive", "Mode to run: interactive, demo, basic, evolution, assertions, violations, health, users, products, single")
	var baseURL = flag.String("url", "http://localhost:8081", "Base URL of the API server")
	var schemaPath = flag.String("schema", "schema/api.yml", "Path to the OpenAPI schema file")
	var endpoint = flag.String("endpoint", "", "Specific endpoint to test (e.g., '/health', '/users', '/users/1')")
	flag.Parse()

	// Ensure schema directory exists
	if err := os.MkdirAll("schema", 0755); err != nil {
		log.Fatalf("Failed to create schema directory: %v", err)
	}

	// Create API client
	client := NewAPIClient(*baseURL, *schemaPath)

	log.Printf("API Client started with base URL: %s", *baseURL)
	log.Printf("Schema will be saved to: %s", *schemaPath)

	switch *mode {
	case "interactive":
		log.Println("Starting interactive demo...")
		client.RunInteractiveDemo()

	case "demo":
		log.Println("Running complete demonstration...")
		client.DemoCompleteScenario()

	case "basic":
		log.Println("Running basic operations...")
		client.DemoBasicOperations()

	case "evolution":
		log.Println("Demonstrating schema evolution...")
		client.DemoSchemaEvolution()

	case "assertions":
		log.Println("Demonstrating failing assertions...")
		client.DemoFailingAssertion()

	case "violations":
		log.Println("Demonstrating schema violations...")
		client.DemoSchemaViolations()

	case "health":
		log.Println("Testing health endpoint...")
		client.PrintResponse(client.HealthCheck())

	case "users":
		log.Println("Testing users endpoints...")
		log.Println("\n--- Get All Users ---")
		client.PrintResponse(client.GetUsers())
		log.Println("\n--- Get User by ID ---")
		client.PrintResponse(client.GetUser(1))

	case "products":
		log.Println("Testing products endpoints...")
		log.Println("\n--- Get All Products ---")
		client.PrintResponse(client.GetProducts())
		log.Println("\n--- Get Product by ID ---")
		client.PrintResponse(client.GetProduct(1))

	case "single":
		if *endpoint == "" {
			log.Println("Error: -endpoint flag required for single mode")
			log.Println("Example: ./test_client -mode=single -endpoint=/health")
			os.Exit(1)
		}
		log.Printf("Testing single endpoint: %s", *endpoint)
		resp, err := client.Get(*endpoint)
		client.PrintResponse(resp, err)

	default:
		log.Printf("Unknown mode: %s", *mode)
		log.Println("Available modes: interactive, demo, basic, evolution, assertions, violations, health, users, products, single")
		os.Exit(1)
	}
}
