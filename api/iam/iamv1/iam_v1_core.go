// Package iamv1 - New implementation using go-sdk-core patterns
// This file demonstrates the modernized approach to building IBM Cloud SDKs
package iamv1

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/IBM-Cloud/bluemix-go/models"
	"github.com/IBM/go-sdk-core/v5/core"
)

const (
	// DefaultServiceURL is the default endpoint for IAM service
	DefaultServiceURL = "https://iam.cloud.ibm.com"

	// DefaultServiceName is the default service name
	DefaultServiceName = "iam"
)

// IamV1 is the new-style service client using go-sdk-core patterns
// This represents the target architecture after migration
type IamV1 struct {
	Service *core.BaseService
	Version *string
}

// IamV1Options provides options for creating an IamV1 service instance
type IamV1Options struct {
	// ServiceName is the name of the service (optional, defaults to DefaultServiceName)
	ServiceName string

	// URL is the service endpoint URL (optional, defaults to DefaultServiceURL)
	URL string

	// Authenticator is required and handles authentication for API requests
	Authenticator core.Authenticator
}

// NewIamV1 creates a new IamV1 service instance using go-sdk-core
//
// Example usage:
//
//	authenticator := &core.IamAuthenticator{
//	    ApiKey: "your-api-key",
//	}
//	iamService, err := NewIamV1(&IamV1Options{
//	    Authenticator: authenticator,
//	})
func NewIamV1(options *IamV1Options) (*IamV1, error) {
	// Validate that authenticator is provided
	if options.Authenticator == nil {
		return nil, fmt.Errorf("authenticator cannot be nil")
	}

	// Set defaults
	if options.ServiceName == "" {
		options.ServiceName = DefaultServiceName
	}
	if options.URL == "" {
		options.URL = DefaultServiceURL
	}

	// Create service options for BaseService
	serviceOptions := &core.ServiceOptions{
		URL:           options.URL,
		Authenticator: options.Authenticator,
	}

	// Create the base service
	baseService, err := core.NewBaseService(serviceOptions)
	if err != nil {
		return nil, err
	}

	return &IamV1{
		Service: baseService,
		Version: core.StringPtr("v1"),
	}, nil
}

// GetServiceURL returns the service URL
func (iamV1 *IamV1) GetServiceURL() string {
	return iamV1.Service.GetServiceURL()
}

// SetServiceURL sets the service URL
func (iamV1 *IamV1) SetServiceURL(url string) error {
	return iamV1.Service.SetServiceURL(url)
}

// DisableSSLVerification disables SSL certificate verification
func (iamV1 *IamV1) DisableSSLVerification() {
	iamV1.Service.DisableSSLVerification()
}

// EnableRetries enables automatic retries
func (iamV1 *IamV1) EnableRetries(maxRetries int, maxInterval time.Duration) {
	iamV1.Service.EnableRetries(maxRetries, maxInterval)
}

// GetEnableGzipCompression returns whether gzip compression is enabled
func (iamV1 *IamV1) GetEnableGzipCompression() bool {
	return iamV1.Service.GetEnableGzipCompression()
}

// SetEnableGzipCompression sets whether to enable gzip compression
func (iamV1 *IamV1) SetEnableGzipCompression(enable bool) {
	iamV1.Service.SetEnableGzipCompression(enable)
}

// ==============================================================================
// API Key Operations - New Style
// ==============================================================================

// GetAPIKeyOptions provides options for the GetAPIKey operation
type GetAPIKeyOptions struct {
	// UUID is the unique identifier of the API key
	UUID *string `json:"uuid" validate:"required,ne="`

	// Headers allows setting custom headers on the request
	Headers map[string]string
}

// NewGetAPIKeyOptions creates a new GetAPIKeyOptions instance
func NewGetAPIKeyOptions(uuid string) *GetAPIKeyOptions {
	return &GetAPIKeyOptions{
		UUID: core.StringPtr(uuid),
	}
}

// SetUUID sets the UUID field
func (options *GetAPIKeyOptions) SetUUID(uuid string) *GetAPIKeyOptions {
	options.UUID = core.StringPtr(uuid)
	return options
}

// SetHeaders sets the Headers field
func (options *GetAPIKeyOptions) SetHeaders(headers map[string]string) *GetAPIKeyOptions {
	options.Headers = headers
	return options
}

// GetAPIKey retrieves an API key by UUID
// Returns the API key details and a detailed response containing status code, headers, etc.
func (iamV1 *IamV1) GetAPIKey(options *GetAPIKeyOptions) (*models.APIKey, *core.DetailedResponse, error) {
	return iamV1.GetAPIKeyWithContext(context.Background(), options)
}

// GetAPIKeyWithContext retrieves an API key by UUID with context support
func (iamV1 *IamV1) GetAPIKeyWithContext(ctx context.Context, options *GetAPIKeyOptions) (*models.APIKey, *core.DetailedResponse, error) {
	// Validate options
	err := core.ValidateNotNil(options, "options cannot be nil")
	if err != nil {
		return nil, nil, err
	}
	err = core.ValidateStruct(options, "options")
	if err != nil {
		return nil, nil, err
	}

	// Build path with parameters
	pathParamsMap := map[string]string{
		"uuid": *options.UUID,
	}

	// Create request builder
	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = iamV1.GetEnableGzipCompression()

	// Resolve URL
	_, err = builder.ResolveRequestURL(iamV1.Service.Options.URL, `/apikeys/{uuid}`, pathParamsMap)
	if err != nil {
		return nil, nil, err
	}

	// Add custom headers
	for headerName, headerValue := range options.Headers {
		builder.AddHeader(headerName, headerValue)
	}

	// Set standard headers
	builder.AddHeader("Accept", "application/json")

	// Build the HTTP request
	request, err := builder.Build()
	if err != nil {
		return nil, nil, err
	}

	// Execute the request
	var rawResponse map[string]json.RawMessage
	response, err := iamV1.Service.Request(request, &rawResponse)
	if err != nil {
		return nil, response, err
	}
	if rawResponse == nil {
		return nil, response, fmt.Errorf("empty response body")
	}

	// Unmarshal the response into the API key resource
	var apiKeyResource APIKeyResource
	err = core.UnmarshalModel(rawResponse, "", &apiKeyResource, UnmarshalAPIKeyResource)
	if err != nil {
		return nil, response, err
	}

	// Convert to model
	result := apiKeyResource.ToModel()
	return &result, response, nil
}

// CreateAPIKeyOptions provides options for the CreateAPIKey operation
type CreateAPIKeyOptions struct {
	// Name of the API key
	Name *string `json:"name" validate:"required"`

	// Description of the API key
	Description *string `json:"description,omitempty"`

	// Entity the API key is bound to
	BoundTo *string `json:"boundTo,omitempty"`

	// Headers allows setting custom headers on the request
	Headers map[string]string
}

// NewCreateAPIKeyOptions creates a new CreateAPIKeyOptions instance
func NewCreateAPIKeyOptions(name string) *CreateAPIKeyOptions {
	return &CreateAPIKeyOptions{
		Name: core.StringPtr(name),
	}
}

// SetName sets the Name field
func (options *CreateAPIKeyOptions) SetName(name string) *CreateAPIKeyOptions {
	options.Name = core.StringPtr(name)
	return options
}

// SetDescription sets the Description field
func (options *CreateAPIKeyOptions) SetDescription(description string) *CreateAPIKeyOptions {
	options.Description = core.StringPtr(description)
	return options
}

// SetBoundTo sets the BoundTo field
func (options *CreateAPIKeyOptions) SetBoundTo(boundTo string) *CreateAPIKeyOptions {
	options.BoundTo = core.StringPtr(boundTo)
	return options
}

// SetHeaders sets the Headers field
func (options *CreateAPIKeyOptions) SetHeaders(headers map[string]string) *CreateAPIKeyOptions {
	options.Headers = headers
	return options
}

// CreateAPIKey creates a new API key
func (iamV1 *IamV1) CreateAPIKey(options *CreateAPIKeyOptions) (*models.APIKey, *core.DetailedResponse, error) {
	return iamV1.CreateAPIKeyWithContext(context.Background(), options)
}

// CreateAPIKeyWithContext creates a new API key with context support
func (iamV1 *IamV1) CreateAPIKeyWithContext(ctx context.Context, options *CreateAPIKeyOptions) (*models.APIKey, *core.DetailedResponse, error) {
	// Validate options
	err := core.ValidateNotNil(options, "options cannot be nil")
	if err != nil {
		return nil, nil, err
	}
	err = core.ValidateStruct(options, "options")
	if err != nil {
		return nil, nil, err
	}

	// Create request builder
	builder := core.NewRequestBuilder(core.POST)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = iamV1.GetEnableGzipCompression()

	// Resolve URL
	_, err = builder.ResolveRequestURL(iamV1.Service.Options.URL, `/apikeys`, nil)
	if err != nil {
		return nil, nil, err
	}

	// Add custom headers
	for headerName, headerValue := range options.Headers {
		builder.AddHeader(headerName, headerValue)
	}

	// Set standard headers
	builder.AddHeader("Accept", "application/json")
	builder.AddHeader("Content-Type", "application/json")

	// Build request body
	body := make(map[string]interface{})
	if options.Name != nil {
		body["name"] = *options.Name
	}
	if options.Description != nil {
		body["description"] = *options.Description
	}
	if options.BoundTo != nil {
		body["boundTo"] = *options.BoundTo
	}

	_, err = builder.SetBodyContentJSON(body)
	if err != nil {
		return nil, nil, err
	}

	// Build the HTTP request
	request, err := builder.Build()
	if err != nil {
		return nil, nil, err
	}

	// Execute the request
	var rawResponse map[string]json.RawMessage
	response, err := iamV1.Service.Request(request, &rawResponse)
	if err != nil {
		return nil, response, err
	}
	if rawResponse == nil {
		return nil, response, fmt.Errorf("empty response body")
	}

	// Unmarshal the response
	var apiKeyResource APIKeyResource
	err = core.UnmarshalModel(rawResponse, "", &apiKeyResource, UnmarshalAPIKeyResource)
	if err != nil {
		return nil, response, err
	}

	// Convert to model
	result := apiKeyResource.ToModel()
	return &result, response, nil
}

// DeleteAPIKeyOptions provides options for the DeleteAPIKey operation
type DeleteAPIKeyOptions struct {
	// UUID is the unique identifier of the API key to delete
	UUID *string `json:"uuid" validate:"required,ne="`

	// Headers allows setting custom headers on the request
	Headers map[string]string
}

// NewDeleteAPIKeyOptions creates a new DeleteAPIKeyOptions instance
func NewDeleteAPIKeyOptions(uuid string) *DeleteAPIKeyOptions {
	return &DeleteAPIKeyOptions{
		UUID: core.StringPtr(uuid),
	}
}

// SetUUID sets the UUID field
func (options *DeleteAPIKeyOptions) SetUUID(uuid string) *DeleteAPIKeyOptions {
	options.UUID = core.StringPtr(uuid)
	return options
}

// SetHeaders sets the Headers field
func (options *DeleteAPIKeyOptions) SetHeaders(headers map[string]string) *DeleteAPIKeyOptions {
	options.Headers = headers
	return options
}

// DeleteAPIKey deletes an API key
func (iamV1 *IamV1) DeleteAPIKey(options *DeleteAPIKeyOptions) (*core.DetailedResponse, error) {
	return iamV1.DeleteAPIKeyWithContext(context.Background(), options)
}

// DeleteAPIKeyWithContext deletes an API key with context support
func (iamV1 *IamV1) DeleteAPIKeyWithContext(ctx context.Context, options *DeleteAPIKeyOptions) (*core.DetailedResponse, error) {
	// Validate options
	err := core.ValidateNotNil(options, "options cannot be nil")
	if err != nil {
		return nil, err
	}
	err = core.ValidateStruct(options, "options")
	if err != nil {
		return nil, err
	}

	// Build path with parameters
	pathParamsMap := map[string]string{
		"uuid": *options.UUID,
	}

	// Create request builder
	builder := core.NewRequestBuilder(core.DELETE)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = iamV1.GetEnableGzipCompression()

	// Resolve URL
	_, err = builder.ResolveRequestURL(iamV1.Service.Options.URL, `/apikeys/{uuid}`, pathParamsMap)
	if err != nil {
		return nil, err
	}

	// Add custom headers
	for headerName, headerValue := range options.Headers {
		builder.AddHeader(headerName, headerValue)
	}

	// Build the HTTP request
	request, err := builder.Build()
	if err != nil {
		return nil, err
	}

	// Execute the request (no response body expected)
	response, err := iamV1.Service.Request(request, nil)

	return response, err
}

// ==============================================================================
// Helper Functions for Unmarshaling
// ==============================================================================

// UnmarshalAPIKeyResource unmarshals an instance of APIKeyResource from the specified map
func UnmarshalAPIKeyResource(m map[string]json.RawMessage, result interface{}) error {
	obj := new(APIKeyResource)

	// Unmarshal metadata
	if v, ok := m["metadata"]; ok {
		var metadata APIKeyMetadata
		err := json.Unmarshal(v, &metadata)
		if err != nil {
			return err
		}
		obj.Metadata = metadata
	}

	// Unmarshal entity
	if v, ok := m["entity"]; ok {
		var entity APIKeyEntity
		err := json.Unmarshal(v, &entity)
		if err != nil {
			return err
		}
		obj.Entity = entity
	}

	// Set the result
	*result.(*APIKeyResource) = *obj
	return nil
}

// ==============================================================================
// List API Keys Operation
// ==============================================================================

// ListAPIKeysOptions provides options for the ListAPIKeys operation
type ListAPIKeysOptions struct {
	// BoundTo - the entity that the API keys are bound to
	BoundTo *string `json:"boundTo,omitempty"`

	// Headers allows setting custom headers on the request
	Headers map[string]string
}

// NewListAPIKeysOptions creates a new ListAPIKeysOptions instance
func NewListAPIKeysOptions() *ListAPIKeysOptions {
	return &ListAPIKeysOptions{}
}

// SetBoundTo sets the BoundTo field
func (options *ListAPIKeysOptions) SetBoundTo(boundTo string) *ListAPIKeysOptions {
	options.BoundTo = core.StringPtr(boundTo)
	return options
}

// SetHeaders sets the Headers field
func (options *ListAPIKeysOptions) SetHeaders(headers map[string]string) *ListAPIKeysOptions {
	options.Headers = headers
	return options
}

// ListAPIKeys lists API keys
func (iamV1 *IamV1) ListAPIKeys(options *ListAPIKeysOptions) ([]models.APIKey, *core.DetailedResponse, error) {
	return iamV1.ListAPIKeysWithContext(context.Background(), options)
}

// ListAPIKeysWithContext lists API keys with context support
func (iamV1 *IamV1) ListAPIKeysWithContext(ctx context.Context, options *ListAPIKeysOptions) ([]models.APIKey, *core.DetailedResponse, error) {
	// Create request builder
	builder := core.NewRequestBuilder(core.GET)
	builder = builder.WithContext(ctx)
	builder.EnableGzipCompression = iamV1.GetEnableGzipCompression()

	// Resolve URL
	_, err := builder.ResolveRequestURL(iamV1.Service.Options.URL, `/apikeys`, nil)
	if err != nil {
		return nil, nil, err
	}

	// Add query parameters
	if options != nil && options.BoundTo != nil {
		builder.AddQuery("boundTo", fmt.Sprint(*options.BoundTo))
	}

	// Add custom headers
	if options != nil {
		for headerName, headerValue := range options.Headers {
			builder.AddHeader(headerName, headerValue)
		}
	}

	// Set standard headers
	builder.AddHeader("Accept", "application/json")

	// Build the HTTP request
	request, err := builder.Build()
	if err != nil {
		return nil, nil, err
	}

	// Execute the request - expecting paginated response
	// For simplicity, we'll get the first page
	var rawResponse struct {
		APIKeys []json.RawMessage `json:"apikeys"`
		Next    *string           `json:"next,omitempty"`
	}

	response, err := iamV1.Service.Request(request, &rawResponse)
	if err != nil {
		// Handle 404 as empty list
		if response != nil && response.GetStatusCode() == http.StatusNotFound {
			return []models.APIKey{}, response, nil
		}
		return nil, response, err
	}

	// Unmarshal API keys
	var apiKeys []models.APIKey
	for _, rawKey := range rawResponse.APIKeys {
		var keyMap map[string]json.RawMessage
		err := json.Unmarshal(rawKey, &keyMap)
		if err != nil {
			return nil, response, err
		}

		var apiKeyResource APIKeyResource
		err = UnmarshalAPIKeyResource(keyMap, &apiKeyResource)
		if err != nil {
			return nil, response, err
		}

		apiKeys = append(apiKeys, apiKeyResource.ToModel())
	}

	return apiKeys, response, nil
}
