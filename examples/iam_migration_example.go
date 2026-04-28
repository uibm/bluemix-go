// Example demonstrating both old and new usage patterns for IAM API
// This shows how to migrate from the current implementation to go-sdk-core patterns
package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/IBM-Cloud/bluemix-go"
	"github.com/IBM-Cloud/bluemix-go/api/iam/iamv1"
	"github.com/IBM-Cloud/bluemix-go/models"
	"github.com/IBM-Cloud/bluemix-go/session"
	"github.com/IBM/go-sdk-core/v5/core"
)

func main() {
	apiKey := "your-api-key-here"

	fmt.Println("=== IAM API Migration Example ===\n")

	// Demonstrate old pattern
	fmt.Println("1. OLD PATTERN (Legacy - Still Works)")
	oldPatternExample(apiKey)

	fmt.Println("\n" + strings.Repeat("=", 50) + "\n")

	// Demonstrate new pattern
	fmt.Println("2. NEW PATTERN (Recommended - Using go-sdk-core)")
	newPatternExample(apiKey)
}

// oldPatternExample shows the current/legacy usage pattern
func oldPatternExample(apiKey string) {
	fmt.Println("   Creating service using session...")

	// Create config with API key
	config := &bluemix.Config{
		BluemixAPIKey: apiKey,
		Region:        "us-south",
	}

	// Create session
	sess, err := session.New(config)
	if err != nil {
		log.Printf("   ERROR: Failed to create session: %v\n", err)
		return
	}

	// Create IAM service (old way)
	iamService, err := iamv1.New(sess)
	if err != nil {
		log.Printf("   ERROR: Failed to create IAM service: %v\n", err)
		return
	}

	fmt.Println("   ✓ Service created successfully")

	// Use the service - Get API key
	fmt.Println("   Fetching API key...")
	uuid := "example-uuid-1234"
	retrievedKey, err := iamService.APIKeys().Get(uuid)
	if err != nil {
		log.Printf("   ERROR: Failed to get API key: %v\n", err)
		return
	}

	fmt.Printf("   ✓ Retrieved API key: %s\n", retrievedKey.Name)

	// Create a new API key
	fmt.Println("   Creating new API key...")
	newKey := models.APIKey{
		Name:        "my-test-key",
		Description: "Test API key created via SDK",
		BoundTo:     "account-123",
	}

	created, err := iamService.APIKeys().Create(newKey)
	if err != nil {
		log.Printf("   ERROR: Failed to create API key: %v\n", err)
		return
	}

	fmt.Printf("   ✓ Created API key: %s (UUID: %s)\n", created.Name, created.UUID)

	// Delete an API key
	fmt.Println("   Deleting API key...")
	err = iamService.APIKeys().Delete(created.UUID)
	if err != nil {
		log.Printf("   ERROR: Failed to delete API key: %v\n", err)
		return
	}

	fmt.Println("   ✓ API key deleted successfully")
}

// newPatternExample shows the new go-sdk-core usage pattern
func newPatternExample(apiKey string) {
	fmt.Println("   Creating service with authenticator...")

	// Create IAM authenticator directly
	authenticator := &core.IamAuthenticator{
		ApiKey: apiKey,
	}

	// Create IAM service (new way - using go-sdk-core)
	iamService, err := iamv1.NewIamV1(&iamv1.IamV1Options{
		Authenticator: authenticator,
		URL:           "https://iam.cloud.ibm.com", // optional, has default
	})
	if err != nil {
		log.Printf("   ERROR: Failed to create IAM service: %v\n", err)
		return
	}

	fmt.Println("   ✓ Service created successfully")

	// Get API key - new style with options
	fmt.Println("   Fetching API key...")
	uuid := "example-uuid-1234"

	getOptions := iamv1.NewGetAPIKeyOptions(uuid)
	// Can also use method chaining:
	// getOptions.SetHeaders(map[string]string{"Custom-Header": "value"})

	retrievedKey, detailedResponse, err := iamService.GetAPIKey(getOptions)
	if err != nil {
		log.Printf("   ERROR: Failed to get API key: %v\n", err)
		return
	}

	fmt.Printf("   ✓ Retrieved API key: %s\n", retrievedKey.Name)
	fmt.Printf("   ✓ Response status: %d\n", detailedResponse.GetStatusCode())
	fmt.Printf("   ✓ Response headers: %v\n", detailedResponse.GetHeaders())

	// Create a new API key - new style
	fmt.Println("   Creating new API key...")

	createOptions := iamv1.NewCreateAPIKeyOptions("my-test-key")
	createOptions.SetDescription("Test API key created via SDK")
	createOptions.SetBoundTo("account-123")

	created, createResponse, err := iamService.CreateAPIKey(createOptions)
	if err != nil {
		log.Printf("   ERROR: Failed to create API key: %v\n", err)
		return
	}

	fmt.Printf("   ✓ Created API key: %s (UUID: %s)\n", created.Name, created.UUID)
	fmt.Printf("   ✓ Response status: %d\n", createResponse.GetStatusCode())

	// Delete an API key - new style
	fmt.Println("   Deleting API key...")

	deleteOptions := iamv1.NewDeleteAPIKeyOptions(created.UUID)
	deleteResponse, err := iamService.DeleteAPIKey(deleteOptions)
	if err != nil {
		log.Printf("   ERROR: Failed to delete API key: %v\n", err)
		return
	}

	fmt.Printf("   ✓ API key deleted successfully (status: %d)\n", deleteResponse.GetStatusCode())
}

// ==============================================================================
// Key Differences Highlighted in Comments
// ==============================================================================

/*
OLD PATTERN:
- Uses session.Session to manage configuration and authentication
- Creates service via iamv1.New(session)
- Service returns repository interfaces (APIKeys(), ServiceIds(), etc.)
- Methods take direct parameters: Get(uuid string)
- Returns only the model: (*models.APIKey, error)
- No access to HTTP response details
- Token refresh handled by session internally

NEW PATTERN:
- Uses core.Authenticator directly for authentication
- Creates service via iamv1.NewIamV1(&IamV1Options{})
- Methods are directly on the service
- Methods take option structs: GetAPIKey(*GetAPIKeyOptions)
- Returns model + detailed response: (*models.APIKey, *core.DetailedResponse, error)
- Full access to HTTP response (status, headers, raw body)
- Token refresh handled by authenticator automatically
- Supports context for cancellation and timeouts
- Follows consistent patterns across all IBM SDKs
- Built-in retry logic
- Better error handling

MIGRATION PATH:
1. Both patterns work simultaneously
2. Update code gradually to new pattern
3. Eventually deprecate old pattern
4. New features only available in new pattern

BENEFITS OF NEW PATTERN:
- Standardized across all IBM Cloud SDKs
- Better observability (access to response details)
- Context support for better request management
- Automatic token refresh without manual intervention
- Consistent option pattern for all methods
- Built-in retries and error handling
- Future-proof as IBM maintains go-sdk-core
*/
