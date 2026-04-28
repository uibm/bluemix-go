package authentication

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	bluemix "github.com/IBM-Cloud/bluemix-go"
	"github.com/IBM-Cloud/bluemix-go/rest"
)

func TestIAMErrorDescription(t *testing.T) {
	tests := []struct {
		name     string
		err      IAMError
		expected string
	}{
		{
			name: "with error details",
			err: IAMError{
				ErrorCode:    "TEST001",
				ErrorMessage: "Test message",
				ErrorDetails: "Detailed description",
			},
			expected: "Detailed description",
		},
		{
			name: "without error details",
			err: IAMError{
				ErrorCode:    "TEST002",
				ErrorMessage: "Test message only",
				ErrorDetails: "",
			},
			expected: "Test message only",
		},
		{
			name: "empty error",
			err: IAMError{
				ErrorCode:    "",
				ErrorMessage: "",
				ErrorDetails: "",
			},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.err.Description()
			if result != tt.expected {
				t.Errorf("Description() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestIAMTokenResponseJSON(t *testing.T) {
	jsonData := `{
		"access_token": "test-access-token",
		"refresh_token": "test-refresh-token",
		"uaa_token": "test-uaa-token",
		"uaa_refresh_token": "test-uaa-refresh",
		"delegated_refresh_token": "test-delegated",
		"token_type": "Bearer"
	}`

	var response IAMTokenResponse
	err := json.Unmarshal([]byte(jsonData), &response)
	if err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if response.AccessToken != "test-access-token" {
		t.Errorf("AccessToken = %q, want test-access-token", response.AccessToken)
	}
	if response.RefreshToken != "test-refresh-token" {
		t.Errorf("RefreshToken = %q, want test-refresh-token", response.RefreshToken)
	}
	if response.TokenType != "Bearer" {
		t.Errorf("TokenType = %q, want Bearer", response.TokenType)
	}
}

func TestNewIAMAuthRepository(t *testing.T) {
	endpoint := "https://iam.test.com"
	config := &bluemix.Config{
		TokenProviderEndpoint: &endpoint,
	}

	client := rest.NewClient()
	repo, err := NewIAMAuthRepository(config, client)

	if err != nil {
		t.Fatalf("NewIAMAuthRepository() error = %v", err)
	}
	if repo == nil {
		t.Fatal("NewIAMAuthRepository() returned nil")
	}
	if repo.endpoint != endpoint {
		t.Errorf("endpoint = %q, want %q", repo.endpoint, endpoint)
	}
}

func TestAuthenticateAPIKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("Expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/identity/token" {
			t.Errorf("Expected /identity/token, got %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(IAMTokenResponse{
			AccessToken:  "test-token",
			RefreshToken: "test-refresh",
			TokenType:    "Bearer",
		})
	}))
	defer server.Close()

	config := &bluemix.Config{
		TokenProviderEndpoint: &server.URL,
	}

	client := rest.NewClient()
	repo, err := NewIAMAuthRepository(config, client)
	if err != nil {
		t.Fatalf("NewIAMAuthRepository() error = %v", err)
	}

	err = repo.AuthenticateAPIKey("test-api-key")
	if err != nil {
		t.Fatalf("AuthenticateAPIKey() error = %v", err)
	}

	if config.IAMAccessToken != "Bearer test-token" {
		t.Errorf("IAMAccessToken = %q, want Bearer test-token", config.IAMAccessToken)
	}
	if config.IAMRefreshToken != "test-refresh" {
		t.Errorf("IAMRefreshToken = %q, want test-refresh", config.IAMRefreshToken)
	}
}

func TestAuthenticatePassword(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(IAMTokenResponse{
			AccessToken:  "password-token",
			RefreshToken: "password-refresh",
			TokenType:    "Bearer",
		})
	}))
	defer server.Close()

	config := &bluemix.Config{
		TokenProviderEndpoint: &server.URL,
	}

	client := rest.NewClient()
	repo, err := NewIAMAuthRepository(config, client)
	if err != nil {
		t.Fatalf("NewIAMAuthRepository() error = %v", err)
	}

	err = repo.AuthenticatePassword("user", "pass")
	if err != nil {
		t.Fatalf("AuthenticatePassword() error = %v", err)
	}

	if config.IAMAccessToken != "Bearer password-token" {
		t.Errorf("IAMAccessToken = %q, want Bearer password-token", config.IAMAccessToken)
	}
}

func TestAuthenticateSSO(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(IAMTokenResponse{
			AccessToken:  "sso-token",
			RefreshToken: "sso-refresh",
			TokenType:    "Bearer",
		})
	}))
	defer server.Close()

	config := &bluemix.Config{
		TokenProviderEndpoint: &server.URL,
	}

	client := rest.NewClient()
	repo, err := NewIAMAuthRepository(config, client)
	if err != nil {
		t.Fatalf("NewIAMAuthRepository() error = %v", err)
	}

	err = repo.AuthenticateSSO("test-passcode")
	if err != nil {
		t.Fatalf("AuthenticateSSO() error = %v", err)
	}

	if config.IAMAccessToken != "Bearer sso-token" {
		t.Errorf("IAMAccessToken = %q, want Bearer sso-token", config.IAMAccessToken)
	}
}

func TestRefreshToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(IAMTokenResponse{
			AccessToken:  "refreshed-token",
			RefreshToken: "new-refresh",
			TokenType:    "Bearer",
		})
	}))
	defer server.Close()

	config := &bluemix.Config{
		TokenProviderEndpoint: &server.URL,
		IAMRefreshToken:       "old-refresh",
	}

	client := rest.NewClient()
	repo, err := NewIAMAuthRepository(config, client)
	if err != nil {
		t.Fatalf("NewIAMAuthRepository() error = %v", err)
	}

	token, err := repo.RefreshToken()
	if err != nil {
		t.Fatalf("RefreshToken() error = %v", err)
	}

	if token != "Bearer refreshed-token" {
		t.Errorf("RefreshToken() = %q, want Bearer refreshed-token", token)
	}
}

func TestAuthenticateAPIKeyError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(IAMError{
			ErrorCode:    "BXNIM0408E",
			ErrorMessage: "Invalid API key",
		})
	}))
	defer server.Close()

	config := &bluemix.Config{
		TokenProviderEndpoint: &server.URL,
	}

	client := rest.NewClient()
	repo, err := NewIAMAuthRepository(config, client)
	if err != nil {
		t.Fatalf("NewIAMAuthRepository() error = %v", err)
	}

	err = repo.AuthenticateAPIKey("invalid-key")
	if err == nil {
		t.Error("Expected error for invalid API key")
	}
}
