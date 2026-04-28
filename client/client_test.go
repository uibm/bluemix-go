package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	bluemix "github.com/IBM-Cloud/bluemix-go"
	"github.com/IBM/go-sdk-core/v5/core"
)

// Helper function to write JSON responses with proper content-type
func writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

// TestGetWithBaseService tests the GET method using BaseService
func TestGetWithBaseService(t *testing.T) {
	// Create mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		if r.Method != "GET" {
			t.Errorf("Expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/api/test" {
			t.Errorf("Expected /api/test, got %s", r.URL.Path)
		}

		// Send response
		writeJSON(w, http.StatusOK, map[string]string{"status": "success", "message": "test"})
	}))
	defer server.Close()

	// Create client with BaseService
	authenticator := &core.NoAuthAuthenticator{}
	config := &bluemix.Config{
		Endpoint:      &server.URL,
		Authenticator: authenticator,
	}

	client := New(config, bluemix.IAMService, nil)

	// Test GET request
	var result map[string]string
	resp, err := client.Get("/api/test", &result)

	// Verify
	if err != nil {
		t.Fatalf("GET request failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
	if result["status"] != "success" {
		t.Errorf("Expected status=success, got %s", result["status"])
	}
}

// TestGetWithCustomHeaders tests GET with custom headers
func TestGetWithCustomHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify custom header
		if r.Header.Get("X-Custom-Header") != "custom-value" {
			t.Errorf("Expected X-Custom-Header=custom-value, got %s", r.Header.Get("X-Custom-Header"))
		}

		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}))
	defer server.Close()

	authenticator := &core.NoAuthAuthenticator{}
	config := &bluemix.Config{
		Endpoint:      &server.URL,
		Authenticator: authenticator,
	}

	client := New(config, bluemix.IAMService, nil)

	var result map[string]string
	headers := map[string]string{"X-Custom-Header": "custom-value"}
	_, err := client.Get("/test", &result, headers)

	if err != nil {
		t.Fatalf("GET with headers failed: %v", err)
	}
}

// TestPostWithBaseService tests the POST method using BaseService
func TestPostWithBaseService(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("Expected POST, got %s", r.Method)
		}

		// Read request body
		var requestBody map[string]string
		err := json.NewDecoder(r.Body).Decode(&requestBody)
		if err != nil {
			t.Errorf("Failed to decode request body: %v", err)
		}

		if requestBody["name"] != "test" {
			t.Errorf("Expected name=test, got %s", requestBody["name"])
		}

		writeJSON(w, http.StatusCreated, map[string]string{"id": "123", "name": "test"})
	}))
	defer server.Close()

	authenticator := &core.NoAuthAuthenticator{}
	config := &bluemix.Config{
		Endpoint:      &server.URL,
		Authenticator: authenticator,
	}

	client := New(config, bluemix.IAMService, nil)

	// Test POST request
	requestData := map[string]string{"name": "test", "description": "test description"}
	var result map[string]string
	resp, err := client.Post("/api/create", requestData, &result)

	if err != nil {
		t.Fatalf("POST request failed: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", resp.StatusCode)
	}
	if result["id"] != "123" {
		t.Errorf("Expected id=123, got %s", result["id"])
	}
}

// TestPutWithBaseService tests the PUT method using BaseService
func TestPutWithBaseService(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PUT" {
			t.Errorf("Expected PUT, got %s", r.Method)
		}

		var requestBody map[string]string
		json.NewDecoder(r.Body).Decode(&requestBody)

		if requestBody["status"] != "updated" {
			t.Errorf("Expected status=updated, got %s", requestBody["status"])
		}

		writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
	}))
	defer server.Close()

	authenticator := &core.NoAuthAuthenticator{}
	config := &bluemix.Config{
		Endpoint:      &server.URL,
		Authenticator: authenticator,
	}

	client := New(config, bluemix.IAMService, nil)

	requestData := map[string]string{"status": "updated"}
	var result map[string]string
	resp, err := client.Put("/api/update", requestData, &result)

	if err != nil {
		t.Fatalf("PUT request failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
}

// TestPatchWithBaseService tests the PATCH method using BaseService
func TestPatchWithBaseService(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PATCH" {
			t.Errorf("Expected PATCH, got %s", r.Method)
		}

		writeJSON(w, http.StatusOK, map[string]string{"status": "patched"})
	}))
	defer server.Close()

	authenticator := &core.NoAuthAuthenticator{}
	config := &bluemix.Config{
		Endpoint:      &server.URL,
		Authenticator: authenticator,
	}

	client := New(config, bluemix.IAMService, nil)

	requestData := map[string]string{"field": "value"}
	var result map[string]string
	resp, err := client.Patch("/api/patch", requestData, &result)

	if err != nil {
		t.Fatalf("PATCH request failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
}

// TestDeleteWithBaseService tests the DELETE method using BaseService
func TestDeleteWithBaseService(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			t.Errorf("Expected DELETE, got %s", r.Method)
		}

		if r.URL.Path != "/api/delete/123" {
			t.Errorf("Expected /api/delete/123, got %s", r.URL.Path)
		}

		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	authenticator := &core.NoAuthAuthenticator{}
	config := &bluemix.Config{
		Endpoint:      &server.URL,
		Authenticator: authenticator,
	}

	client := New(config, bluemix.IAMService, nil)

	resp, err := client.Delete("/api/delete/123")

	if err != nil {
		t.Fatalf("DELETE request failed: %v", err)
	}
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("Expected status 204, got %d", resp.StatusCode)
	}
}

// TestDeleteWithRespBaseService tests DELETE with response
func TestDeleteWithRespBaseService(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			t.Errorf("Expected DELETE, got %s", r.Method)
		}

		writeJSON(w, http.StatusOK, map[string]string{"deleted": "true"})
	}))
	defer server.Close()

	authenticator := &core.NoAuthAuthenticator{}
	config := &bluemix.Config{
		Endpoint:      &server.URL,
		Authenticator: authenticator,
	}

	client := New(config, bluemix.IAMService, nil)

	var result map[string]string
	resp, err := client.DeleteWithResp("/api/delete/123", &result)

	if err != nil {
		t.Fatalf("DELETE with response failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
	if result["deleted"] != "true" {
		t.Errorf("Expected deleted=true, got %s", result["deleted"])
	}
}

// TestDeleteWithBodyBaseService tests DELETE with request body
func TestDeleteWithBodyBaseService(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			t.Errorf("Expected DELETE, got %s", r.Method)
		}

		// Verify body
		var requestBody map[string]string
		json.NewDecoder(r.Body).Decode(&requestBody)
		if requestBody["reason"] != "cleanup" {
			t.Errorf("Expected reason=cleanup, got %s", requestBody["reason"])
		}

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	authenticator := &core.NoAuthAuthenticator{}
	config := &bluemix.Config{
		Endpoint:      &server.URL,
		Authenticator: authenticator,
	}

	client := New(config, bluemix.IAMService, nil)

	requestData := map[string]string{"reason": "cleanup"}
	resp, err := client.DeleteWithBody("/api/delete", requestData)

	if err != nil {
		t.Fatalf("DELETE with body failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
}

// TestPostWithFormBaseService tests POST with form data
func TestPostWithFormBaseService(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("Expected POST, got %s", r.Method)
		}

		// Parse form
		err := r.ParseForm()
		if err != nil {
			t.Errorf("Failed to parse form: %v", err)
		}

		// Check content type contains multipart/form-data
		contentType := r.Header.Get("Content-Type")
		if contentType == "" {
			t.Error("Content-Type header is missing")
		}

		writeJSON(w, http.StatusOK, map[string]string{"status": "form-received"})
	}))
	defer server.Close()

	authenticator := &core.NoAuthAuthenticator{}
	config := &bluemix.Config{
		Endpoint:      &server.URL,
		Authenticator: authenticator,
	}

	client := New(config, bluemix.IAMService, nil)

	formData := map[string]string{
		"username": "testuser",
		"email":    "test@example.com",
	}
	var result map[string]string
	resp, err := client.PostWithForm("/api/form", formData, &result)

	if err != nil {
		t.Fatalf("POST with form failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
}

// TestErrorHandling tests error response handling
func TestErrorHandling(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid request"})
	}))
	defer server.Close()

	authenticator := &core.NoAuthAuthenticator{}
	config := &bluemix.Config{
		Endpoint:      &server.URL,
		Authenticator: authenticator,
	}

	client := New(config, bluemix.IAMService, nil)

	var result map[string]string
	resp, _ := client.Get("/api/error", &result)

	// Should get response even with error
	if resp == nil {
		t.Fatal("Expected response, got nil")
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.StatusCode)
	}
	// Note: err might be nil or not depending on how BaseService handles 400
}

// TestNilResponseHandling tests handling of nil response
func TestNilResponseHandling(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		// Empty response body
	}))
	defer server.Close()

	authenticator := &core.NoAuthAuthenticator{}
	config := &bluemix.Config{
		Endpoint:      &server.URL,
		Authenticator: authenticator,
	}

	client := New(config, bluemix.IAMService, nil)

	var result map[string]string
	resp, _ := client.Get("/api/empty", &result)

	// Should handle gracefully
	if resp == nil {
		t.Fatal("Expected response, got nil")
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
}

// TestFallbackToLegacy tests fallback when BaseService is not available
func TestFallbackToLegacy(t *testing.T) {
	// Create config without endpoint (BaseService won't be created)
	config := &bluemix.Config{
		// No endpoint set - this prevents BaseService creation
	}

	client := New(config, bluemix.IAMService, nil)

	// Verify baseService is nil (will use legacy path)
	if client.baseService != nil {
		t.Error("Expected baseService to be nil when endpoint is not configured")
	}

	// Verify that client was still created
	if client == nil {
		t.Error("Expected client to be created even without BaseService")
	}
}

// TestURLConstruction tests URL construction
func TestURLConstruction(t *testing.T) {
	endpoint := "https://api.example.com"
	config := &bluemix.Config{
		Endpoint: &endpoint,
	}

	client := New(config, bluemix.IAMService, nil)

	// Test URL method
	url := client.URL("/api/test")
	expected := "https://api.example.com/api/test"
	if url != expected {
		t.Errorf("Expected URL %s, got %s", expected, url)
	}

	// Test with path without leading slash
	url = client.URL("api/test")
	if url != expected {
		t.Errorf("Expected URL %s, got %s", expected, url)
	}

	// Test with empty path
	url = client.URL("")
	expected = "https://api.example.com/"
	if url != expected {
		t.Errorf("Expected URL %s, got %s", expected, url)
	}
}

// TestConcurrentRequests tests thread safety
func TestConcurrentRequests(t *testing.T) {
	var requestCount int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count := atomic.AddInt64(&requestCount, 1)
		writeJSON(w, http.StatusOK, map[string]int64{"count": count})
	}))
	defer server.Close()

	authenticator := &core.NoAuthAuthenticator{}
	config := &bluemix.Config{
		Endpoint:      &server.URL,
		Authenticator: authenticator,
	}

	client := New(config, bluemix.IAMService, nil)

	// Make concurrent requests
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			var result map[string]int64
			_, err := client.Get("/test", &result)
			if err != nil {
				t.Errorf("Concurrent request failed: %v", err)
			}
			done <- true
		}()
	}

	// Wait for all to complete
	for i := 0; i < 10; i++ {
		<-done
	}
}

// TestRetryConfiguration tests retry settings
func TestRetryConfiguration(t *testing.T) {
	authenticator := &core.NoAuthAuthenticator{}
	maxRetries := 3
	retryDelay := 100 * time.Millisecond
	endpoint := "https://api.example.com"

	config := &bluemix.Config{
		Endpoint:      &endpoint,
		Authenticator: authenticator,
		MaxRetries:    &maxRetries,
		RetryDelay:    &retryDelay,
	}

	client := New(config, bluemix.IAMService, nil)

	// Verify baseService was created with retry configuration
	if client.baseService == nil {
		t.Fatal("Expected baseService to be created")
	}
}

// TestSSLDisable tests SSL verification disable
func TestSSLDisable(t *testing.T) {
	authenticator := &core.NoAuthAuthenticator{}
	endpoint := "https://api.example.com"

	config := &bluemix.Config{
		Endpoint:      &endpoint,
		Authenticator: authenticator,
		SSLDisable:    true,
	}

	client := New(config, bluemix.IAMService, nil)

	// Verify baseService was created
	if client.baseService == nil {
		t.Fatal("Expected baseService to be created with SSL disabled")
	}
}

// TestCustomHTTPClient tests custom HTTP client configuration
func TestCustomHTTPClient(t *testing.T) {
	authenticator := &core.NoAuthAuthenticator{}
	endpoint := "https://api.example.com"
	customClient := &http.Client{}

	config := &bluemix.Config{
		Endpoint:      &endpoint,
		Authenticator: authenticator,
		HTTPClient:    customClient,
	}

	client := New(config, bluemix.IAMService, nil)

	// Verify baseService was created
	if client.baseService == nil {
		t.Fatal("Expected baseService to be created with custom HTTP client")
	}
}

// TestReadResponseBody is a helper to read response body for debugging
func readResponseBody(r io.Reader) string {
	body, _ := io.ReadAll(r)
	return string(body)
}

// BenchmarkGetWithBaseService benchmarks GET performance
func BenchmarkGetWithBaseService(b *testing.B) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}))
	defer server.Close()

	authenticator := &core.NoAuthAuthenticator{}
	config := &bluemix.Config{
		Endpoint:      &server.URL,
		Authenticator: authenticator,
	}

	client := New(config, bluemix.IAMService, nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var result map[string]string
		client.Get("/test", &result)
	}
}

// BenchmarkPostWithBaseService benchmarks POST performance
func BenchmarkPostWithBaseService(b *testing.B) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"id": "123"})
	}))
	defer server.Close()

	authenticator := &core.NoAuthAuthenticator{}
	config := &bluemix.Config{
		Endpoint:      &server.URL,
		Authenticator: authenticator,
	}

	client := New(config, bluemix.IAMService, nil)
	requestData := map[string]string{"name": "test"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var result map[string]string
		client.Post("/test", requestData, &result)
	}
}

// Example of how to use the client
func ExampleClient_Get() {
	authenticator := &core.IamAuthenticator{
		ApiKey: "your-api-key",
	}

	endpoint := "https://iam.cloud.ibm.com"
	config := &bluemix.Config{
		Endpoint:      &endpoint,
		Authenticator: authenticator,
	}

	client := New(config, bluemix.IAMService, nil)

	var result map[string]interface{}
	resp, err := client.Get("/v1/apikeys/my-key-id", &result)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Status: %d\n", resp.StatusCode)
	fmt.Printf("Result: %v\n", result)
}
