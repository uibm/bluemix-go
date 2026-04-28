// Package client provides a generic client to be used by all services
package client

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	gohttp "net/http"
	"path"
	"strings"
	"sync"
	"time"

	bluemix "github.com/IBM-Cloud/bluemix-go"
	"github.com/IBM-Cloud/bluemix-go/bmxerror"
	"github.com/IBM-Cloud/bluemix-go/http"
	"github.com/IBM-Cloud/bluemix-go/rest"
	"github.com/IBM/go-sdk-core/v5/core"
)

// TokenProvider ...
type TokenProvider interface {
	RefreshToken() (string, error)
	GetPasscode() (string, error)
	AuthenticatePassword(string, string) error
	AuthenticateAPIKey(string) error
	AuthenticateAssume(string, string) error
	GetKubeTokens() (string, string, error)
	FetchAuthorizationData(core.Authenticator) error
}

/*type PaginatedResourcesHandler interface {
    Resources(rawResponse []byte, curPath string) (resources []interface{}, nextPath string, err error)
}

//HandlePagination ...
type HandlePagination func(c *Client, path string, paginated PaginatedResourcesHandler, cb func(interface{}) bool) (resp *gohttp.Response, err error)
*/

// Client is the base client for all service api client
// Now internally uses go-sdk-core BaseService while maintaining backward compatibility
type Client struct {
	// BaseService handles HTTP communication using go-sdk-core
	baseService *core.BaseService

	// Legacy fields - kept for backward compatibility
	Config         *bluemix.Config
	DefaultHeader  gohttp.Header
	ServiceName    bluemix.ServiceName
	TokenRefresher TokenProvider
	//HandlePagination HandlePagination

	headerLock sync.Mutex
}

// Config stores any generic service client configurations
type Config struct {
	Config   *bluemix.Config
	Endpoint string
}

// New creates a new Client that uses go-sdk-core BaseService internally
// while maintaining backward compatibility with the existing API
func New(c *bluemix.Config, serviceName bluemix.ServiceName, refresher TokenProvider) *Client {
	client := &Client{
		Config:         c,
		ServiceName:    serviceName,
		TokenRefresher: refresher,
		DefaultHeader:  getDefaultAuthHeaders(serviceName, c),
	}

	// Create BaseService using go-sdk-core
	// This handles authentication, retries, and HTTP communication
	if c.Endpoint != nil && *c.Endpoint != "" {
		authenticator, err := c.GetAuthenticator()
		if err != nil {
			// Fallback to no-auth if we can't create an authenticator
			// This maintains backward compatibility for edge cases
			authenticator = &core.NoAuthAuthenticator{}
		}

		serviceOptions := &core.ServiceOptions{
			URL:           *c.Endpoint,
			Authenticator: authenticator,
		}

		baseService, err := core.NewBaseService(serviceOptions)
		if err == nil {
			client.baseService = baseService

			// Configure retries if specified
			if c.MaxRetries != nil {
				client.baseService.EnableRetries(*c.MaxRetries, *c.RetryDelay)
			}

			// Set HTTP client if provided
			if c.HTTPClient != nil {
				client.baseService.SetHTTPClient(c.HTTPClient)
			}

			// Disable SSL verification if requested
			if c.SSLDisable {
				client.baseService.DisableSSLVerification()
			}
		}
	}

	return client
}

// SendRequest ...
func (c *Client) SendRequest(r *rest.Request, respV interface{}) (*gohttp.Response, error) {

	retries := *c.Config.MaxRetries
	if retries < 1 {
		return c.MakeRequest(r, respV)
	}
	wait := *c.Config.RetryDelay

	return c.tryHTTPRequest(retries, wait, r, respV)
}

// MakeRequest ...
func (c *Client) MakeRequest(r *rest.Request, respV interface{}) (*gohttp.Response, error) {
	httpClient := c.Config.HTTPClient
	if httpClient == nil {
		httpClient = gohttp.DefaultClient
	}
	restClient := &rest.Client{
		DefaultHeader: c.DefaultHeader,
		HTTPClient:    httpClient,
	}
	resp, err := restClient.Do(r, respV, nil)
	// The response returned by go HTTP client.Do() could be nil if request timeout.
	// For convenience, we ensure that response returned by this method is always not nil.
	if resp == nil {
		return new(gohttp.Response), err
	}
	if err != nil {
		if (resp.StatusCode == 401 || resp.StatusCode == 403) && c.TokenRefresher != nil {
			log.Println("Authentication failed. Trying token refresh")
			c.headerLock.Lock()
			defer c.headerLock.Unlock()
			var err error
			if c.Config.Authenticator != nil {
				log.Println("Retrying authentication using authenticator")
				err = c.TokenRefresher.FetchAuthorizationData(c.Config.Authenticator)
			} else if c.Config.BluemixAPIKey != "" && c.Config.IAMTrustedProfileID == "" {
				log.Println("Retrying authentication using API Key")
				err = c.TokenRefresher.AuthenticateAPIKey(c.Config.BluemixAPIKey)
			} else if c.Config.BluemixAPIKey != "" && c.Config.IAMTrustedProfileID != "" {
				log.Println("Retrying authentication using API Key and Trusted Profile ID")
				err = c.TokenRefresher.AuthenticateAssume(c.Config.BluemixAPIKey, c.Config.IAMTrustedProfileID)
			} else if c.Config.IAMRefreshToken != "" {
				log.Println("Retrying authentication using Refresh Token")
				_, err = c.TokenRefresher.RefreshToken()
			}
			switch err.(type) {
			case nil:
				restClient.DefaultHeader = getDefaultAuthHeaders(c.ServiceName, c.Config)
				for k := range c.DefaultHeader {
					r.Del(k)
				}
				c.DefaultHeader = restClient.DefaultHeader
				resp, err := restClient.Do(r, respV, nil)
				if resp == nil {
					return new(gohttp.Response), err
				}
				if err != nil {
					err = bmxerror.WrapNetworkErrors(resp.Request.URL.Host, err)
				}
				return resp, err
			case *bmxerror.InvalidTokenError:
				return resp, bmxerror.NewRequestFailure("InvalidToken", fmt.Sprintf("%v", err), 401)
			default:
				return resp, fmt.Errorf("Error: %v", err)
			}
		}

	}
	return resp, err
}

func (c *Client) tryHTTPRequest(retries int, wait time.Duration, r *rest.Request, respV interface{}) (*gohttp.Response, error) {

	resp, err := c.MakeRequest(r, respV)
	if err != nil {
		if !isRetryable(err) {
			if resp == nil {
				return new(gohttp.Response), err
			}
			return resp, err
		}
		if retries--; retries >= 0 {
			time.Sleep(wait)
			return c.tryHTTPRequest(
				retries, wait, r, respV)
		}
	}
	if resp == nil {
		return new(gohttp.Response), err
	}
	return resp, err
}

// Get ...
func (c *Client) Get(path string, respV interface{}, extraHeader ...interface{}) (*gohttp.Response, error) {
	// If baseService is available, use it (go-sdk-core path)
	if c.baseService != nil {
		return c.getWithBaseService(path, respV, extraHeader...)
	}

	// Fallback to legacy implementation
	r := rest.GetRequest(c.URL(path))
	for _, t := range extraHeader {
		addToRequestHeader(t, r)
	}
	return c.SendRequest(r, respV)
}

// getWithBaseService uses go-sdk-core BaseService for GET requests
func (c *Client) getWithBaseService(path string, respV interface{}, extraHeader ...interface{}) (*gohttp.Response, error) {
	builder := core.NewRequestBuilder(core.GET)

	// Resolve URL
	fullURL := c.URL(path)
	_, err := builder.ResolveRequestURL(fullURL, "", nil)
	if err != nil {
		return nil, err
	}

	// Add default headers (for backward compatibility)
	for key, values := range c.DefaultHeader {
		for _, value := range values {
			builder.AddHeader(key, value)
		}
	}

	// Add extra headers
	for _, t := range extraHeader {
		if headers, ok := t.(map[string]string); ok {
			for key, value := range headers {
				builder.AddHeader(key, value)
			}
		}
	}

	// Build request
	request, err := builder.Build()
	if err != nil {
		return nil, err
	}

	// Execute using BaseService (handles retries and token refresh automatically)
	detailedResponse, err := c.baseService.Request(request, respV)

	// Convert to legacy response format for backward compatibility
	return convertDetailedResponse(detailedResponse, request), err
}

// Put ...
func (c *Client) Put(path string, data interface{}, respV interface{}, extraHeader ...interface{}) (*gohttp.Response, error) {
	// If baseService is available, use it (go-sdk-core path)
	if c.baseService != nil {
		return c.putWithBaseService(path, data, respV, extraHeader...)
	}

	// Fallback to legacy implementation
	r := rest.PutRequest(c.URL(path)).Body(data)
	for _, t := range extraHeader {
		addToRequestHeader(t, r)
	}
	return c.SendRequest(r, respV)
}

// putWithBaseService uses go-sdk-core BaseService for PUT requests
func (c *Client) putWithBaseService(path string, data interface{}, respV interface{}, extraHeader ...interface{}) (*gohttp.Response, error) {
	builder := core.NewRequestBuilder(core.PUT)

	// Resolve URL
	fullURL := c.URL(path)
	_, err := builder.ResolveRequestURL(fullURL, "", nil)
	if err != nil {
		return nil, err
	}

	// Add default headers
	for key, values := range c.DefaultHeader {
		for _, value := range values {
			builder.AddHeader(key, value)
		}
	}

	// Add extra headers
	for _, t := range extraHeader {
		if headers, ok := t.(map[string]string); ok {
			for key, value := range headers {
				builder.AddHeader(key, value)
			}
		}
	}

	// Add body if present
	if data != nil {
		_, err = builder.SetBodyContentJSON(data)
		if err != nil {
			return nil, err
		}
	}

	// Build request
	request, err := builder.Build()
	if err != nil {
		return nil, err
	}

	// Execute using BaseService
	detailedResponse, err := c.baseService.Request(request, respV)

	return convertDetailedResponse(detailedResponse, request), err
}

// Patch ...
func (c *Client) Patch(path string, data interface{}, respV interface{}, extraHeader ...interface{}) (*gohttp.Response, error) {
	// If baseService is available, use it (go-sdk-core path)
	if c.baseService != nil {
		return c.patchWithBaseService(path, data, respV, extraHeader...)
	}

	// Fallback to legacy implementation
	r := rest.PatchRequest(c.URL(path)).Body(data)
	for _, t := range extraHeader {
		addToRequestHeader(t, r)
	}
	return c.SendRequest(r, respV)
}

// patchWithBaseService uses go-sdk-core BaseService for PATCH requests
func (c *Client) patchWithBaseService(path string, data interface{}, respV interface{}, extraHeader ...interface{}) (*gohttp.Response, error) {
	builder := core.NewRequestBuilder(core.PATCH)

	// Resolve URL
	fullURL := c.URL(path)
	_, err := builder.ResolveRequestURL(fullURL, "", nil)
	if err != nil {
		return nil, err
	}

	// Add default headers
	for key, values := range c.DefaultHeader {
		for _, value := range values {
			builder.AddHeader(key, value)
		}
	}

	// Add extra headers
	for _, t := range extraHeader {
		if headers, ok := t.(map[string]string); ok {
			for key, value := range headers {
				builder.AddHeader(key, value)
			}
		}
	}

	// Add body if present
	if data != nil {
		_, err = builder.SetBodyContentJSON(data)
		if err != nil {
			return nil, err
		}
	}

	// Build request
	request, err := builder.Build()
	if err != nil {
		return nil, err
	}

	// Execute using BaseService
	detailedResponse, err := c.baseService.Request(request, respV)

	return convertDetailedResponse(detailedResponse, request), err
}

// Post ...
func (c *Client) Post(path string, data interface{}, respV interface{}, extraHeader ...interface{}) (*gohttp.Response, error) {
	// If baseService is available, use it (go-sdk-core path)
	if c.baseService != nil {
		return c.postWithBaseService(path, data, respV, extraHeader...)
	}

	// Fallback to legacy implementation
	r := rest.PostRequest(c.URL(path)).Body(data)
	for _, t := range extraHeader {
		addToRequestHeader(t, r)
	}

	return c.SendRequest(r, respV)
}

// postWithBaseService uses go-sdk-core BaseService for POST requests
func (c *Client) postWithBaseService(path string, data interface{}, respV interface{}, extraHeader ...interface{}) (*gohttp.Response, error) {
	builder := core.NewRequestBuilder(core.POST)

	// Resolve URL
	fullURL := c.URL(path)
	_, err := builder.ResolveRequestURL(fullURL, "", nil)
	if err != nil {
		return nil, err
	}

	// Add default headers
	for key, values := range c.DefaultHeader {
		for _, value := range values {
			builder.AddHeader(key, value)
		}
	}

	// Add extra headers
	for _, t := range extraHeader {
		if headers, ok := t.(map[string]string); ok {
			for key, value := range headers {
				builder.AddHeader(key, value)
			}
		}
	}

	// Add body if present
	if data != nil {
		_, err = builder.SetBodyContentJSON(data)
		if err != nil {
			return nil, err
		}
	}

	// Build request
	request, err := builder.Build()
	if err != nil {
		return nil, err
	}

	// Execute using BaseService
	detailedResponse, err := c.baseService.Request(request, respV)

	return convertDetailedResponse(detailedResponse, request), err
}

// PostWithForm ...
func (c *Client) PostWithForm(path string, form interface{}, respV interface{}, extraHeader ...interface{}) (*gohttp.Response, error) {
	// If baseService is available, use it (go-sdk-core path)
	if c.baseService != nil {
		return c.postWithFormBaseService(path, form, respV, extraHeader...)
	}

	// Fallback to legacy implementation
	r := rest.PostRequest(c.URL(path))
	for _, t := range extraHeader {
		addToRequestHeader(t, r)
	}
	addToRequestForm(form, r)

	return c.SendRequest(r, respV)
}

// postWithFormBaseService uses go-sdk-core BaseService for POST with form data
func (c *Client) postWithFormBaseService(path string, form interface{}, respV interface{}, extraHeader ...interface{}) (*gohttp.Response, error) {
	builder := core.NewRequestBuilder(core.POST)

	// Resolve URL
	fullURL := c.URL(path)
	_, err := builder.ResolveRequestURL(fullURL, "", nil)
	if err != nil {
		return nil, err
	}

	// Add default headers
	for key, values := range c.DefaultHeader {
		for _, value := range values {
			builder.AddHeader(key, value)
		}
	}

	// Add extra headers
	for _, t := range extraHeader {
		if headers, ok := t.(map[string]string); ok {
			for key, value := range headers {
				builder.AddHeader(key, value)
			}
		}
	}

	// Add form data
	if formData, ok := form.(map[string]string); ok {
		for key, value := range formData {
			builder.AddFormData(key, "", "", value)
		}
	}

	// Build request
	request, err := builder.Build()
	if err != nil {
		return nil, err
	}

	// Execute using BaseService
	detailedResponse, err := c.baseService.Request(request, respV)

	return convertDetailedResponse(detailedResponse, request), err
}

// Delete ...
func (c *Client) Delete(path string, extraHeader ...interface{}) (*gohttp.Response, error) {
	// If baseService is available, use it (go-sdk-core path)
	if c.baseService != nil {
		return c.deleteWithBaseService(path, nil, nil, extraHeader...)
	}

	// Fallback to legacy implementation
	r := rest.DeleteRequest(c.URL(path))
	for _, t := range extraHeader {
		addToRequestHeader(t, r)
	}
	return c.SendRequest(r, nil)
}

// DeleteWithResp ...
func (c *Client) DeleteWithResp(path string, respV interface{}, extraHeader ...interface{}) (*gohttp.Response, error) {
	// If baseService is available, use it (go-sdk-core path)
	if c.baseService != nil {
		return c.deleteWithBaseService(path, nil, respV, extraHeader...)
	}

	// Fallback to legacy implementation
	r := rest.DeleteRequest(c.URL(path))
	for _, t := range extraHeader {
		addToRequestHeader(t, r)
	}
	return c.SendRequest(r, respV)
}

// DeleteWithBody ...
func (c *Client) DeleteWithBody(path string, data interface{}, extraHeader ...interface{}) (*gohttp.Response, error) {
	// If baseService is available, use it (go-sdk-core path)
	if c.baseService != nil {
		return c.deleteWithBaseService(path, data, nil, extraHeader...)
	}

	// Fallback to legacy implementation
	r := rest.DeleteRequest(c.URL(path)).Body(data)
	for _, t := range extraHeader {
		addToRequestHeader(t, r)
	}
	return c.SendRequest(r, nil)
}

// deleteWithBaseService uses go-sdk-core BaseService for DELETE requests
func (c *Client) deleteWithBaseService(path string, data interface{}, respV interface{}, extraHeader ...interface{}) (*gohttp.Response, error) {
	builder := core.NewRequestBuilder(core.DELETE)

	// Resolve URL
	fullURL := c.URL(path)
	_, err := builder.ResolveRequestURL(fullURL, "", nil)
	if err != nil {
		return nil, err
	}

	// Add default headers
	for key, values := range c.DefaultHeader {
		for _, value := range values {
			builder.AddHeader(key, value)
		}
	}

	// Add extra headers
	for _, t := range extraHeader {
		if headers, ok := t.(map[string]string); ok {
			for key, value := range headers {
				builder.AddHeader(key, value)
			}
		}
	}

	// Add body if present (for DeleteWithBody)
	if data != nil {
		_, err = builder.SetBodyContentJSON(data)
		if err != nil {
			return nil, err
		}
	}

	// Build request
	request, err := builder.Build()
	if err != nil {
		return nil, err
	}

	// Execute using BaseService
	detailedResponse, err := c.baseService.Request(request, respV)

	return convertDetailedResponse(detailedResponse, request), err
}

func addToRequestHeader(h interface{}, r *rest.Request) {
	switch v := h.(type) {
	case map[string]string:
		for key, value := range v {
			r.Set(key, value)
		}
	}
}

func addToRequestForm(h interface{}, r *rest.Request) {
	switch v := h.(type) {
	case map[string]string:
		for key, value := range v {
			r.Field(key, value)
		}
	}
}

/*//GetPaginated ...
func (c *Client) GetPaginated(path string, paginated PaginatedResourcesHandler, cb func(interface{}) bool) (resp *gohttp.Response, err error) {
    return c.HandlePagination(c, path, paginated, cb)
}*/

type PaginatedResourcesHandler interface {
	Resources(rawResponse []byte, curPath string) (resources []interface{}, nextPath string, err error)
}

func (c *Client) GetPaginated(path string, paginated PaginatedResourcesHandler, cb func(interface{}) bool) (resp *gohttp.Response, err error) {
	for path != "" {
		var raw json.RawMessage
		resp, err = c.Get(path, &raw)
		if err != nil {
			return
		}

		var resources []interface{}
		var nextPath string
		resources, nextPath, err = paginated.Resources([]byte(raw), path)
		if err != nil {
			err = fmt.Errorf("%s: Error parsing JSON", err.Error())
			return
		}

		for _, resource := range resources {
			if !cb(resource) {
				return
			}
		}

		path = nextPath
	}
	return
}

// URL ...
func (c *Client) URL(path string) string {
	return *c.Config.Endpoint + cleanPath(path)
}

func cleanPath(p string) string {
	if p == "" {
		return "/"
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return path.Clean(p)
}

const (
	userAgentHeader         = "User-Agent"
	originalUserAgentHeader = "X-Original-User-Agent"
	authorizationHeader     = "Authorization"
	uaaAccessTokenHeader    = "X-Auth-Uaa-Token"
	userAccessTokenHeader   = "X-Auth-User-Token"
	iamRefreshTokenHeader   = "X-Auth-Refresh-Token"
	crRefreshTokenHeader    = "RefreshToken"
)

func getDefaultAuthHeaders(serviceName bluemix.ServiceName, c *bluemix.Config) gohttp.Header {
	h := gohttp.Header{}
	h.Set(originalUserAgentHeader, c.UserAgent)
	switch serviceName {
	case bluemix.MccpService, bluemix.AccountService:
		h.Set(userAgentHeader, http.UserAgent())
		h.Set(authorizationHeader, c.UAAAccessToken)
	case bluemix.ContainerService:
		h.Set(userAgentHeader, http.UserAgent())
		h.Set(authorizationHeader, c.IAMAccessToken)
		h.Set(uaaAccessTokenHeader, c.UAAAccessToken)
	case bluemix.VpcContainerService:
		h.Set(userAgentHeader, http.UserAgent())
		h.Set(authorizationHeader, c.IAMAccessToken)
	case bluemix.SchematicsService:
		h.Set(userAgentHeader, http.UserAgent())
		h.Set(authorizationHeader, c.IAMAccessToken)
		h.Set(iamRefreshTokenHeader, c.IAMRefreshToken)
	case bluemix.ContainerRegistryService:
		h.Set(userAgentHeader, http.UserAgent())
		h.Set(authorizationHeader, c.IAMAccessToken)
		h.Set(crRefreshTokenHeader, c.IAMRefreshToken)
	case bluemix.IAMPAPService, bluemix.AccountServicev1, bluemix.ResourceCatalogrService, bluemix.ResourceControllerService, bluemix.ResourceControllerServicev2, bluemix.ResourceManagementService, bluemix.ResourceManagementServicev2, bluemix.IAMService, bluemix.IAMUUMService, bluemix.IAMUUMServicev2, bluemix.IAMPAPServicev2, bluemix.CseService:
		h.Set(authorizationHeader, c.IAMAccessToken)
		h.Set(userAgentHeader, http.UserAgent())
	case bluemix.UserManagement:
		h.Set(userAgentHeader, http.UserAgent())
		h.Set(authorizationHeader, c.IAMAccessToken)
	case bluemix.CisService:
		h.Set(userAgentHeader, http.UserAgent())
		h.Set(userAccessTokenHeader, c.IAMAccessToken)
	case bluemix.GlobalSearchService, bluemix.GlobalTaggingService:
		h.Set(userAgentHeader, http.UserAgent())
		h.Set(authorizationHeader, c.IAMAccessToken)
		h.Set(iamRefreshTokenHeader, c.IAMRefreshToken)
	case bluemix.ICDService:
		h.Set(userAgentHeader, http.UserAgent())
		h.Set(authorizationHeader, c.IAMAccessToken)
	case bluemix.CertificateManager:
		h.Set(userAgentHeader, http.UserAgent())
		h.Set(authorizationHeader, c.IAMAccessToken)
	case bluemix.HPCService:
		h.Set(userAgentHeader, http.UserAgent())
		h.Set(authorizationHeader, c.IAMAccessToken)
	case bluemix.FunctionsService:
		h.Set(userAgentHeader, http.UserAgent())
		h.Set(authorizationHeader, c.IAMAccessToken)

	default:
		log.Println("Unknown service - No auth headers set")
	}
	return h
}

func isTimeout(err error) bool {
	if bmErr, ok := err.(bmxerror.RequestFailure); ok {
		switch bmErr.StatusCode() {
		case 408, 504, 599, 429, 500, 502, 520, 503, 403:
			return true
		}
	}

	if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
		return true
	}

	if netErr, ok := err.(*net.OpError); ok && netErr.Timeout() {
		return true
	}

	if netErr, ok := err.(net.UnknownNetworkError); ok && netErr.Timeout() {
		return true
	}

	return false
}

func isRetryable(err error) bool {
	return isTimeout(err)
}

// convertDetailedResponse converts a core.DetailedResponse to http.Response
// for backward compatibility with legacy code that expects http.Response
func convertDetailedResponse(detailedResponse *core.DetailedResponse, request *gohttp.Request) *gohttp.Response {
	if detailedResponse == nil {
		// Return empty response for backward compatibility
		return &gohttp.Response{
			StatusCode: 0,
			Header:     make(gohttp.Header),
			Request:    request,
		}
	}

	// Construct http.Response from DetailedResponse
	response := &gohttp.Response{
		StatusCode: detailedResponse.GetStatusCode(),
		Header:     detailedResponse.GetHeaders(),
		Request:    request,
	}

	return response
}
