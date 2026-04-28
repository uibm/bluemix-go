package bluemix

import (
	"testing"

	"github.com/IBM/go-sdk-core/v5/core"
)

// TestGetAuthenticatorWithExistingAuthenticator tests that existing authenticator is returned
func TestGetAuthenticatorWithExistingAuthenticator(t *testing.T) {
	existingAuth := &core.IamAuthenticator{
		ApiKey: "test-key",
	}

	config := &Config{
		Authenticator: existingAuth,
	}

	auth, err := config.GetAuthenticator()
	if err != nil {
		t.Fatalf("GetAuthenticator() failed: %v", err)
	}

	if auth != existingAuth {
		t.Error("Expected same authenticator instance to be returned")
	}
}

// TestGetAuthenticatorWithBluemixAPIKey tests IAM authenticator creation from API key
func TestGetAuthenticatorWithBluemixAPIKey(t *testing.T) {
	config := &Config{
		BluemixAPIKey: "my-api-key",
	}

	auth, err := config.GetAuthenticator()
	if err != nil {
		t.Fatalf("GetAuthenticator() failed: %v", err)
	}

	// Verify it's an IAM authenticator
	iamAuth, ok := auth.(*core.IamAuthenticator)
	if !ok {
		t.Fatalf("Expected IamAuthenticator, got %T", auth)
	}

	if iamAuth.ApiKey != "my-api-key" {
		t.Errorf("Expected ApiKey=my-api-key, got %s", iamAuth.ApiKey)
	}

	// Verify it was stored in config
	if config.Authenticator == nil {
		t.Error("Expected authenticator to be stored in config")
	}
}

// TestGetAuthenticatorWithTokenProviderEndpoint tests IAM authenticator with custom endpoint
func TestGetAuthenticatorWithTokenProviderEndpoint(t *testing.T) {
	customEndpoint := "https://custom-iam.example.com"
	config := &Config{
		BluemixAPIKey:         "my-api-key",
		TokenProviderEndpoint: &customEndpoint,
	}

	auth, err := config.GetAuthenticator()
	if err != nil {
		t.Fatalf("GetAuthenticator() failed: %v", err)
	}

	iamAuth, ok := auth.(*core.IamAuthenticator)
	if !ok {
		t.Fatalf("Expected IamAuthenticator, got %T", auth)
	}

	if iamAuth.URL != customEndpoint {
		t.Errorf("Expected URL=%s, got %s", customEndpoint, iamAuth.URL)
	}
}

// TestGetAuthenticatorWithIAMAccessToken tests Bearer token authenticator creation
func TestGetAuthenticatorWithIAMAccessToken(t *testing.T) {
	config := &Config{
		IAMAccessToken: "Bearer my-token-123",
	}

	auth, err := config.GetAuthenticator()
	if err != nil {
		t.Fatalf("GetAuthenticator() failed: %v", err)
	}

	bearerAuth, ok := auth.(*core.BearerTokenAuthenticator)
	if !ok {
		t.Fatalf("Expected BearerTokenAuthenticator, got %T", auth)
	}

	if bearerAuth.BearerToken != "Bearer my-token-123" {
		t.Errorf("Expected token=Bearer my-token-123, got %s", bearerAuth.BearerToken)
	}

	// Verify it was stored in config
	if config.Authenticator == nil {
		t.Error("Expected authenticator to be stored in config")
	}
}

// TestGetAuthenticatorWithIBMIDPassword tests Basic authenticator creation
func TestGetAuthenticatorWithIBMIDPassword(t *testing.T) {
	config := &Config{
		IBMID:         "user@example.com",
		IBMIDPassword: "password123",
	}

	auth, err := config.GetAuthenticator()
	if err != nil {
		t.Fatalf("GetAuthenticator() failed: %v", err)
	}

	basicAuth, ok := auth.(*core.BasicAuthenticator)
	if !ok {
		t.Fatalf("Expected BasicAuthenticator, got %T", auth)
	}

	if basicAuth.Username != "user@example.com" {
		t.Errorf("Expected Username=user@example.com, got %s", basicAuth.Username)
	}

	if basicAuth.Password != "password123" {
		t.Errorf("Expected Password=password123, got %s", basicAuth.Password)
	}
}

// TestGetAuthenticatorPriority tests priority order of authentication methods
func TestGetAuthenticatorPriority(t *testing.T) {
	// Authenticator should take priority over everything
	existingAuth := &core.NoAuthAuthenticator{}
	config := &Config{
		Authenticator:  existingAuth,
		BluemixAPIKey:  "api-key",
		IAMAccessToken: "token",
		IBMID:          "user",
		IBMIDPassword:  "pass",
	}

	auth, err := config.GetAuthenticator()
	if err != nil {
		t.Fatalf("GetAuthenticator() failed: %v", err)
	}

	if auth != existingAuth {
		t.Error("Expected existing authenticator to take priority")
	}

	// BluemixAPIKey should take priority over IAMAccessToken
	config2 := &Config{
		BluemixAPIKey:  "api-key",
		IAMAccessToken: "token",
		IBMID:          "user",
		IBMIDPassword:  "pass",
	}

	auth2, err := config2.GetAuthenticator()
	if err != nil {
		t.Fatalf("GetAuthenticator() failed: %v", err)
	}

	if _, ok := auth2.(*core.IamAuthenticator); !ok {
		t.Error("Expected IamAuthenticator when BluemixAPIKey is provided")
	}

	// IAMAccessToken should take priority over IBMID/Password
	config3 := &Config{
		IAMAccessToken: "token",
		IBMID:          "user",
		IBMIDPassword:  "pass",
	}

	auth3, err := config3.GetAuthenticator()
	if err != nil {
		t.Fatalf("GetAuthenticator() failed: %v", err)
	}

	if _, ok := auth3.(*core.BearerTokenAuthenticator); !ok {
		t.Error("Expected BearerTokenAuthenticator when IAMAccessToken is provided")
	}
}

// TestGetAuthenticatorWithEmptyConfig tests error when no auth method is provided
func TestGetAuthenticatorWithEmptyConfig(t *testing.T) {
	config := &Config{}

	_, err := config.GetAuthenticator()
	if err == nil {
		t.Error("Expected error for config with no authentication method")
	}

	// Verify error message is helpful
	if err != nil {
		errMsg := err.Error()
		if errMsg == "" {
			t.Error("Expected non-empty error message")
		}
	}
}

// TestGetAuthenticatorWithPartialIBMID tests error when only IBMID is provided
func TestGetAuthenticatorWithPartialIBMID(t *testing.T) {
	// Only IBMID, no password
	config := &Config{
		IBMID: "user@example.com",
	}

	_, err := config.GetAuthenticator()
	if err == nil {
		t.Error("Expected error when only IBMID is provided without password")
	}
}

// TestGetAuthenticatorCaching tests that authenticator is cached
func TestGetAuthenticatorCaching(t *testing.T) {
	config := &Config{
		BluemixAPIKey: "my-api-key",
	}

	// First call should create authenticator
	auth1, err := config.GetAuthenticator()
	if err != nil {
		t.Fatalf("GetAuthenticator() failed: %v", err)
	}

	// Second call should return cached authenticator
	auth2, err := config.GetAuthenticator()
	if err != nil {
		t.Fatalf("GetAuthenticator() second call failed: %v", err)
	}

	if auth1 != auth2 {
		t.Error("Expected same authenticator instance to be returned on second call")
	}
}

// TestValidateConfigForService tests service config validation
func TestValidateConfigForService(t *testing.T) {
	// Test with valid config
	endpoint := "https://api.example.com"
	config := &Config{
		BluemixAPIKey: "test-key",
		Endpoint:      &endpoint,
	}

	err := config.ValidateConfigForService(IAMService)
	if err != nil {
		t.Errorf("ValidateConfigForService() failed for valid config: %v", err)
	}

	// Test with region instead of endpoint
	config2 := &Config{
		BluemixAPIKey: "test-key",
		Region:        "us-south",
	}

	err = config2.ValidateConfigForService(IAMService)
	if err != nil {
		t.Errorf("ValidateConfigForService() failed with region: %v", err)
	}

	// Test with authenticator
	config3 := &Config{
		Authenticator: &core.NoAuthAuthenticator{},
		Region:        "us-south",
	}

	err = config3.ValidateConfigForService(IAMService)
	if err != nil {
		t.Errorf("ValidateConfigForService() failed with authenticator: %v", err)
	}
}

// TestValidateConfigForServiceMissingAuth tests validation error for missing auth
func TestValidateConfigForServiceMissingAuth(t *testing.T) {
	endpoint := "https://api.example.com"
	config := &Config{
		Endpoint: &endpoint,
		// No authentication method
	}

	err := config.ValidateConfigForService(IAMService)
	if err == nil {
		t.Error("Expected error for config without authentication")
	}
}

// TestValidateConfigForServiceMissingEndpoint tests validation error for missing endpoint
func TestValidateConfigForServiceMissingEndpoint(t *testing.T) {
	config := &Config{
		BluemixAPIKey: "test-key",
		// No region or endpoint
	}

	err := config.ValidateConfigForService(IAMService)
	if err == nil {
		t.Error("Expected error for config without region or endpoint")
	}
}

// TestConfigCopy tests config copy functionality
func TestConfigCopy(t *testing.T) {
	endpoint1 := "https://api1.example.com"
	config1 := &Config{
		BluemixAPIKey: "key1",
		Endpoint:      &endpoint1,
		Region:        "us-south",
	}

	// Copy without merge
	config2 := config1.Copy()

	if config2.BluemixAPIKey != "key1" {
		t.Error("Copy did not preserve BluemixAPIKey")
	}
	if config2.Region != "us-south" {
		t.Error("Copy did not preserve Region")
	}
	if *config2.Endpoint != endpoint1 {
		t.Error("Copy did not preserve Endpoint")
	}

	// Verify it's a different instance
	config2.BluemixAPIKey = "key2"
	if config1.BluemixAPIKey == "key2" {
		t.Error("Modifying copy affected original")
	}
}

// TestConfigCopyWithMerge tests config copy with merge
func TestConfigCopyWithMerge(t *testing.T) {
	endpoint1 := "https://api1.example.com"
	endpoint2 := "https://api2.example.com"

	config1 := &Config{
		BluemixAPIKey: "key1",
		Endpoint:      &endpoint1,
		Region:        "us-south",
	}

	mergeConfig := &Config{
		Endpoint: &endpoint2,
	}

	config2 := config1.Copy(mergeConfig)

	// Should have merged endpoint
	if *config2.Endpoint != endpoint2 {
		t.Errorf("Expected endpoint=%s, got %s", endpoint2, *config2.Endpoint)
	}

	// Should preserve other fields
	if config2.BluemixAPIKey != "key1" {
		t.Error("Copy with merge did not preserve BluemixAPIKey")
	}
	if config2.Region != "us-south" {
		t.Error("Copy with merge did not preserve Region")
	}
}

// ExampleConfig_GetAuthenticator demonstrates authenticator usage
func ExampleConfig_GetAuthenticator() {
	// Create config with API key
	config := &Config{
		BluemixAPIKey: "your-api-key-here",
	}

	// Get authenticator (creates IamAuthenticator internally)
	auth, err := config.GetAuthenticator()
	if err != nil {
		panic(err)
	}

	// Use authenticator with services
	_ = auth // authenticator ready to use
}

// ExampleConfig_GetAuthenticator_withExistingAuth demonstrates using existing authenticator
func ExampleConfig_GetAuthenticator_withExistingAuth() {
	// Create authenticator directly
	auth := &core.IamAuthenticator{
		ApiKey: "your-api-key",
		URL:    "https://iam.cloud.ibm.com", // optional
	}

	// Create config with authenticator
	config := &Config{
		Authenticator: auth,
	}

	// GetAuthenticator returns the same instance
	retrievedAuth, _ := config.GetAuthenticator()
	_ = retrievedAuth // same as auth
}
