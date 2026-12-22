package client

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Client represents the Airtel Cloud API client
type Client struct {
	BaseURL          *url.URL
	APIKey           string
	APISecret        string
	Region           string
	Organization     string
	ProjectName      string
	SubnetID         string
	AvailabilityZone string
	HTTPClient       *http.Client
	UserAgent        string
	iamAuth          *iamAuthSession
}

// APIError represents an error response from the API
type APIError struct {
	StatusCode int    `json:"status_code"`
	Message    string `json:"message"`
	Code       int    `json:"code"`
}

// UnmarshalJSON accepts both {"message": ...} and FastAPI-style {"detail": ...}
// error bodies (detail may be a string or a structured validation list).
func (e *APIError) UnmarshalJSON(data []byte) error {
	var raw struct {
		StatusCode int             `json:"status_code"`
		Message    string          `json:"message"`
		Code       int             `json:"code"`
		Detail     json.RawMessage `json:"detail"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	e.StatusCode = raw.StatusCode
	e.Message = raw.Message
	e.Code = raw.Code
	if e.Message == "" && len(raw.Detail) > 0 && string(raw.Detail) != "null" {
		var s string
		if err := json.Unmarshal(raw.Detail, &s); err == nil {
			e.Message = s
		} else {
			e.Message = string(raw.Detail)
		}
	}
	return nil
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API Error %d: %s (code: %d)", e.StatusCode, e.Message, e.Code)
}

// NewClient creates a new Airtel Cloud API client using legacy Ce-Auth HMAC authentication.
func NewClient(endpoint, apiKey, apiSecret, region, organization, projectName, subnetID string) (*Client, error) {
	return NewClientWithIAM(endpoint, apiKey, apiSecret, region, organization, projectName, subnetID, nil)
}

// NewClientWithIAM creates a new Airtel Cloud API client. When iamCfg is non-nil,
// requests are signed with Cloud IAM APC SigV4 instead of legacy Ce-Auth.
func NewClientWithIAM(endpoint, apiKey, apiSecret, region, organization, projectName, subnetID string, iamCfg *IAMAuthConfig) (*Client, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("API key is required")
	}
	if apiSecret == "" {
		return nil, fmt.Errorf("API secret is required")
	}

	baseURL, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("invalid API endpoint: %w", err)
	}

	var iamSession *iamAuthSession
	var httpClient *http.Client
	if iamCfg != nil {
		iamSession, err = newIAMAuthSession(apiKey, apiSecret, *iamCfg)
		if err != nil {
			return nil, err
		}
		httpClient, err = newIAMHTTPClient(baseURL, iamCfg)
		if err != nil {
			return nil, err
		}
	} else {
		httpClient = &http.Client{
			Timeout: 120 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				// Some backend flows redirect to internal service DNS names such as
				// ccp-extension:8000. Rewrite those redirects to the configured
				// public API endpoint so clients outside that network can proceed.
				if strings.EqualFold(req.URL.Hostname(), "ccp-extension") {
					req.URL.Scheme = baseURL.Scheme
					req.URL.Host = baseURL.Host
				}
				return nil
			},
		}
	}

	return &Client{
		BaseURL:      baseURL,
		APIKey:       apiKey,
		APISecret:    apiSecret,
		Region:       region,
		Organization: organization,
		ProjectName:  projectName,
		SubnetID:     subnetID,
		HTTPClient:   httpClient,
		UserAgent:    "terraform-provider-airtelcloud/0.3.0",
		iamAuth:      iamSession,
	}, nil
}

// WithSubnetID returns a shallow copy of the client with SubnetID set.
func (c *Client) WithSubnetID(subnetID string) *Client {
	copy := *c
	copy.SubnetID = subnetID
	return &copy
}

// WithAvailabilityZone returns a shallow copy of the client with AvailabilityZone set.
func (c *Client) WithAvailabilityZone(az string) *Client {
	copy := *c
	copy.AvailabilityZone = az
	return &copy
}

// generateHMACAuth generates the Ce-Auth header value using HMAC-SHA256
// Format: apiKey.expiry.signature
func (c *Client) generateHMACAuth() string {
	// Generate expiry timestamp (current time + 120 seconds)
	expiry := time.Now().Unix() + 120

	// Create the message: apiKey.expiry
	data := c.APIKey + "." + strconv.FormatInt(expiry, 10)

	// Generate HMAC-SHA256 signature
	h := hmac.New(sha256.New, []byte(c.APISecret))
	h.Write([]byte(data))
	signature := hex.EncodeToString(h.Sum(nil))

	// Combine data and signature: apiKey.expiry.signature
	return data + "." + signature
}

// normalizePath prepends the default /api prefix to paths that don't already
// carry a service prefix. Keypairs live behind /ext, which is served as-is.
func normalizePath(path string) string {
	if strings.HasPrefix(path, "/api") || strings.HasPrefix(path, "/ext") {
		return path
	}
	return "/api" + path
}

// resolveURL resolves a request path against c.BaseURL while preserving any
// gateway path prefix configured on BaseURL (for example, "/cmp-api").
func (c *Client) resolveURL(path string) (*url.URL, error) {
	path = normalizePath(path)

	rel, err := url.Parse(path)
	if err != nil {
		return nil, fmt.Errorf("invalid path: %w", err)
	}

	basePath := strings.TrimRight(c.BaseURL.Path, "/")
	if basePath != "" && strings.HasPrefix(rel.Path, "/") && !strings.HasPrefix(rel.Path, basePath+"/") && rel.Path != basePath {
		rel.Path = basePath + rel.Path
		if rel.RawPath != "" {
			rel.RawPath = basePath + rel.RawPath
		}
	}

	return c.BaseURL.ResolveReference(rel), nil
}

// applyHeadersAndAuth sets standard Airtel Cloud headers and applies either
// Cloud IAM APC SigV4 signing or legacy Ce-Auth HMAC authentication.
func (c *Client) applyHeadersAndAuth(ctx context.Context, req *http.Request, body []byte, includeXAZ bool) error {
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.UserAgent)
	req.Header.Set("ce-region", c.Region)

	// Add organization headers if specified
	if c.Organization != "" {
		req.Header.Set("organisation-name", c.Organization)
		req.Header.Set("organisation-id", c.Organization)
	}

	// Add project name header if specified
	if c.ProjectName != "" {
		req.Header.Set("Project-Name", c.ProjectName)
	}

	// Add subnet-id header if specified (required by volume API for provider lookup)
	if c.SubnetID != "" {
		req.Header.Set("subnet-id", c.SubnetID)
	}

	// Add availability zone header if specified
	if c.AvailabilityZone != "" {
		req.Header.Set("ce-availability-zone", c.AvailabilityZone)
		if includeXAZ {
			req.Header.Set("x-az", c.AvailabilityZone)
		}
	}

	if c.iamAuth != nil {
		cellID := c.iamAuth.cfg.CellID
		if cellID == "" {
			cellID = c.ProjectName
		}
		if cellID != "" {
			req.Header.Set("Cellid", cellID)
		}
		return c.iamAuth.signRequest(ctx, req, body)
	}

	req.Header.Set("Ce-Auth", c.generateHMACAuth())
	return nil
}

// doRequest performs an HTTP request with proper authentication and error handling
func (c *Client) doRequest(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
	u, err := c.resolveURL(path)
	if err != nil {
		return nil, err
	}

	var bodyBytes []byte
	var bodyReader io.Reader
	var contentType string

	if body != nil {
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(bodyBytes)
		contentType = "application/json"
	}

	req, err := http.NewRequestWithContext(ctx, method, u.String(), bodyReader)
	if err != nil {
		return nil, err
	}

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	if err := c.applyHeadersAndAuth(ctx, req, bodyBytes, true); err != nil {
		return nil, err
	}

	// Log request details in debug mode
	tflog.Debug(ctx, "Making API request", map[string]interface{}{
		"method":       method,
		"url":          u.String(),
		"headers":      redactHeaders(req.Header),
		"content_type": contentType,
	})

	// Log request body in debug mode (excluding sensitive data)
	if len(bodyBytes) > 0 {
		tflog.Debug(ctx, "Request body", map[string]interface{}{
			"body": string(bodyBytes),
		})
	}

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		tflog.Error(ctx, "HTTP request failed", map[string]interface{}{
			"error": err.Error(),
			"url":   u.String(),
		})
		return nil, err
	}

	// Log response details in debug mode
	tflog.Debug(ctx, "Received API response", map[string]interface{}{
		"status_code": resp.StatusCode,
		"status":      resp.Status,
		"headers":     resp.Header,
	})

	if resp.StatusCode >= 400 {
		defer resp.Body.Close()

		// Read response body for logging and error parsing
		bodyBytes, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			tflog.Error(ctx, "Failed to read error response body", map[string]interface{}{
				"error": readErr.Error(),
			})
			return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
		}

		// Log error response body in debug mode
		tflog.Debug(ctx, "Error response body", map[string]interface{}{
			"body": string(bodyBytes),
		})

		var apiErr APIError
		if err := json.Unmarshal(bodyBytes, &apiErr); err != nil {
			tflog.Error(ctx, "Failed to parse error response", map[string]interface{}{
				"error": err.Error(),
				"body":  string(bodyBytes),
			})
			return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
		}
		apiErr.StatusCode = resp.StatusCode
		return nil, &apiErr
	}

	return resp, nil
}

// doFormRequest performs an HTTP request with form-data encoding
func (c *Client) doFormRequest(ctx context.Context, method, path string, formData map[string]interface{}) (*http.Response, error) {
	u, err := c.resolveURL(path)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	// Add form fields
	for key, value := range formData {
		if value == nil {
			continue
		}

		switch v := value.(type) {
		case string:
			if v != "" {
				_ = writer.WriteField(key, v)
			}
		case []string:
			for _, item := range v {
				if item != "" {
					_ = writer.WriteField(key, item)
				}
			}
		case int:
			_ = writer.WriteField(key, fmt.Sprintf("%d", v))
		case int64:
			_ = writer.WriteField(key, fmt.Sprintf("%d", v))
		case bool:
			_ = writer.WriteField(key, fmt.Sprintf("%t", v))
		case fmt.Stringer:
			_ = writer.WriteField(key, v.String())
		default:
			_ = writer.WriteField(key, fmt.Sprintf("%v", v))
		}
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("close multipart writer: %w", err)
	}

	bodyBytes := buf.Bytes()
	req, err := http.NewRequestWithContext(ctx, method, u.String(), bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())
	if err := c.applyHeadersAndAuth(ctx, req, bodyBytes, true); err != nil {
		return nil, err
	}

	// Log form request details in debug mode
	tflog.Debug(ctx, "Making form API request", map[string]interface{}{
		"method":       method,
		"url":          u.String(),
		"headers":      redactHeaders(req.Header),
		"form_fields":  redactFormData(formData),
		"content_type": writer.FormDataContentType(),
	})

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		tflog.Error(ctx, "Form HTTP request failed", map[string]interface{}{
			"error": err.Error(),
			"url":   u.String(),
		})
		return nil, err
	}

	// Log response details in debug mode
	tflog.Debug(ctx, "Received form API response", map[string]interface{}{
		"status_code": resp.StatusCode,
		"status":      resp.Status,
		"headers":     resp.Header,
	})

	if resp.StatusCode >= 400 {
		defer resp.Body.Close()

		// Read response body for logging and error parsing
		bodyBytes, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			tflog.Error(ctx, "Failed to read form error response body", map[string]interface{}{
				"error": readErr.Error(),
			})
			return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
		}

		// Log error response body in debug mode
		tflog.Debug(ctx, "Form error response body", map[string]interface{}{
			"body": string(bodyBytes),
		})

		var apiErr APIError
		if err := json.Unmarshal(bodyBytes, &apiErr); err != nil {
			tflog.Error(ctx, "Failed to parse form error response", map[string]interface{}{
				"error": err.Error(),
				"body":  string(bodyBytes),
			})
			return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
		}
		apiErr.StatusCode = resp.StatusCode
		return nil, &apiErr
	}

	return resp, nil
}

// Get performs a GET request
func (c *Client) Get(ctx context.Context, path string, v interface{}) error {
	resp, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if v != nil {
		// Read response body for logging
		bodyBytes, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			tflog.Error(ctx, "Failed to read response body", map[string]interface{}{
				"error": readErr.Error(),
			})
			return readErr
		}

		// Log successful response body in debug mode
		tflog.Debug(ctx, "GET response body", map[string]interface{}{
			"body": string(bodyBytes),
		})

		return json.Unmarshal(bodyBytes, v)
	}

	return nil
}

// Post performs a POST request
func (c *Client) Post(ctx context.Context, path string, body interface{}, v interface{}) error {
	resp, err := c.doRequest(ctx, "POST", path, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if v != nil {
		// Read response body for logging
		bodyBytes, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			tflog.Error(ctx, "Failed to read POST response body", map[string]interface{}{
				"error": readErr.Error(),
			})
			return readErr
		}

		// Log successful response body in debug mode
		tflog.Debug(ctx, "POST response body", map[string]interface{}{
			"body": string(bodyBytes),
		})

		return json.Unmarshal(bodyBytes, v)
	}

	return nil
}

// PostForm performs a POST request with form-data encoding
func (c *Client) PostForm(ctx context.Context, path string, formData map[string]interface{}, v interface{}) error {
	resp, err := c.doFormRequest(ctx, "POST", path, formData)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if v != nil {
		// Read response body for logging
		bodyBytes, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			tflog.Error(ctx, "Failed to read PostForm response body", map[string]interface{}{
				"error": readErr.Error(),
			})
			return readErr
		}

		// Log successful response body in debug mode
		tflog.Debug(ctx, "PostForm response body", map[string]interface{}{
			"body": string(bodyBytes),
		})

		return json.Unmarshal(bodyBytes, v)
	}

	return nil
}

// PutForm performs a PUT request with form-data encoding
func (c *Client) PutForm(ctx context.Context, path string, formData map[string]interface{}, v interface{}) error {
	resp, err := c.doFormRequest(ctx, "PUT", path, formData)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if v != nil {
		// Read response body for logging
		bodyBytes, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			tflog.Error(ctx, "Failed to read PutForm response body", map[string]interface{}{
				"error": readErr.Error(),
			})
			return readErr
		}

		// Log successful response body in debug mode
		tflog.Debug(ctx, "PutForm response body", map[string]interface{}{
			"body": string(bodyBytes),
		})

		return json.Unmarshal(bodyBytes, v)
	}

	return nil
}

// Put performs a PUT request
func (c *Client) Put(ctx context.Context, path string, body interface{}, v interface{}) error {
	resp, err := c.doRequest(ctx, "PUT", path, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if v != nil {
		// Read response body for logging
		bodyBytes, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			tflog.Error(ctx, "Failed to read PUT response body", map[string]interface{}{
				"error": readErr.Error(),
			})
			return readErr
		}

		// Log successful response body in debug mode
		tflog.Debug(ctx, "PUT response body", map[string]interface{}{
			"body": string(bodyBytes),
		})

		return json.Unmarshal(bodyBytes, v)
	}

	return nil
}

// Patch performs a PATCH request
func (c *Client) Patch(ctx context.Context, path string, body interface{}, v interface{}) error {
	resp, err := c.doRequest(ctx, "PATCH", path, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if v != nil {
		// Read response body for logging
		bodyBytes, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			tflog.Error(ctx, "Failed to read PATCH response body", map[string]interface{}{
				"error": readErr.Error(),
			})
			return readErr
		}

		// Log successful response body in debug mode
		tflog.Debug(ctx, "PATCH response body", map[string]interface{}{
			"body": string(bodyBytes),
		})

		return json.Unmarshal(bodyBytes, v)
	}

	return nil
}

// doURLEncodedFormRequest performs an HTTP request with application/x-www-form-urlencoded encoding
// sensitiveFormFields lists form parameters whose values must never reach the logs.
// Terraform's Sensitive attribute flag masks values in CLI output but has no effect
// on provider debug logs, so the client redacts them itself.
var sensitiveFormFields = map[string]struct{}{
	"vm_password":         {},
	"vm_confirm_password": {},
}

// redactFormData returns a copy of formData with sensitive values masked, suitable
// for debug logging. The input map is not mutated.
func redactFormData(formData map[string]interface{}) map[string]interface{} {
	redacted := make(map[string]interface{}, len(formData))
	for key, value := range formData {
		if _, ok := sensitiveFormFields[strings.ToLower(key)]; ok {
			redacted[key] = "***REDACTED***"
			continue
		}
		redacted[key] = value
	}
	return redacted
}

func (c *Client) doURLEncodedFormRequest(ctx context.Context, method, path string, formData map[string]interface{}) (*http.Response, error) {
	u, err := c.resolveURL(path)
	if err != nil {
		return nil, err
	}

	values := url.Values{}

	// Add form fields
	for key, value := range formData {
		if value == nil {
			continue
		}

		switch v := value.(type) {
		case string:
			if v != "" {
				values.Add(key, v)
			}
		case []string:
			for _, item := range v {
				if item != "" {
					values.Add(key, item)
				}
			}
		case int:
			values.Add(key, fmt.Sprintf("%d", v))
		case int64:
			values.Add(key, fmt.Sprintf("%d", v))
		case bool:
			values.Add(key, fmt.Sprintf("%t", v))
		case fmt.Stringer:
			values.Add(key, v.String())
		default:
			values.Add(key, fmt.Sprintf("%v", v))
		}
	}

	bodyBytes := []byte(values.Encode())

	req, err := http.NewRequestWithContext(ctx, method, u.String(), bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if err := c.applyHeadersAndAuth(ctx, req, bodyBytes, false); err != nil {
		return nil, err
	}

	// Log URL-encoded form request details in debug mode
	tflog.Debug(ctx, "Making URL-encoded form API request", map[string]interface{}{
		"method":       method,
		"url":          u.String(),
		"headers":      redactHeaders(req.Header),
		"form_fields":  redactFormData(formData),
		"content_type": "application/x-www-form-urlencoded",
	})

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		tflog.Error(ctx, "URL-encoded form HTTP request failed", map[string]interface{}{
			"error": err.Error(),
			"url":   u.String(),
		})
		return nil, err
	}

	// Log response details in debug mode
	tflog.Debug(ctx, "Received URL-encoded form API response", map[string]interface{}{
		"status_code": resp.StatusCode,
		"status":      resp.Status,
		"headers":     resp.Header,
	})

	if resp.StatusCode >= 400 {
		defer resp.Body.Close()

		// Read response body for logging and error parsing
		bodyBytes, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			tflog.Error(ctx, "Failed to read URL-encoded form error response body", map[string]interface{}{
				"error": readErr.Error(),
			})
			return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
		}

		// Log error response body in debug mode
		tflog.Debug(ctx, "URL-encoded form error response body", map[string]interface{}{
			"body": string(bodyBytes),
		})

		var apiErr APIError
		if err := json.Unmarshal(bodyBytes, &apiErr); err != nil {
			tflog.Error(ctx, "Failed to parse URL-encoded form error response", map[string]interface{}{
				"error": err.Error(),
				"body":  string(bodyBytes),
			})
			return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
		}
		apiErr.StatusCode = resp.StatusCode
		return nil, &apiErr
	}

	return resp, nil
}

// PostURLEncodedForm performs a POST request with application/x-www-form-urlencoded encoding
func (c *Client) PostURLEncodedForm(ctx context.Context, path string, formData map[string]interface{}, v interface{}) error {
	resp, err := c.doURLEncodedFormRequest(ctx, "POST", path, formData)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if v != nil {
		bodyBytes, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			tflog.Error(ctx, "Failed to read PostURLEncodedForm response body", map[string]interface{}{
				"error": readErr.Error(),
			})
			return readErr
		}

		tflog.Debug(ctx, "PostURLEncodedForm response body", map[string]interface{}{
			"body": string(bodyBytes),
		})

		return json.Unmarshal(bodyBytes, v)
	}

	return nil
}

// PutURLEncodedForm performs a PUT request with application/x-www-form-urlencoded encoding
func (c *Client) PutURLEncodedForm(ctx context.Context, path string, formData map[string]interface{}, v interface{}) error {
	resp, err := c.doURLEncodedFormRequest(ctx, "PUT", path, formData)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if v != nil {
		bodyBytes, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			tflog.Error(ctx, "Failed to read PutURLEncodedForm response body", map[string]interface{}{
				"error": readErr.Error(),
			})
			return readErr
		}

		tflog.Debug(ctx, "PutURLEncodedForm response body", map[string]interface{}{
			"body": string(bodyBytes),
		})

		return json.Unmarshal(bodyBytes, v)
	}

	return nil
}

// PatchURLEncodedForm performs a PATCH request with application/x-www-form-urlencoded encoding
func (c *Client) PatchURLEncodedForm(ctx context.Context, path string, formData map[string]interface{}, v interface{}) error {
	resp, err := c.doURLEncodedFormRequest(ctx, "PATCH", path, formData)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if v != nil {
		bodyBytes, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			tflog.Error(ctx, "Failed to read PatchURLEncodedForm response body", map[string]interface{}{
				"error": readErr.Error(),
			})
			return readErr
		}

		tflog.Debug(ctx, "PatchURLEncodedForm response body", map[string]interface{}{
			"body": string(bodyBytes),
		})

		return json.Unmarshal(bodyBytes, v)
	}

	return nil
}

// Delete performs a DELETE request
func (c *Client) Delete(ctx context.Context, path string) error {
	resp, err := c.doRequest(ctx, "DELETE", path, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	bodyBytes, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		tflog.Error(ctx, "Failed to read DELETE response body", map[string]interface{}{
			"error": readErr.Error(),
			"path":  path,
		})
		return readErr
	}

	tflog.Debug(ctx, "DELETE response details", map[string]interface{}{
		"path":        path,
		"status_code": resp.StatusCode,
		"status":      resp.Status,
		"body":        string(bodyBytes),
	})

	return nil
}

// DeleteWithBody performs a DELETE request with a JSON body.
func (c *Client) DeleteWithBody(ctx context.Context, path string, body interface{}, v interface{}) error {
	resp, err := c.doRequest(ctx, "DELETE", path, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	bodyBytes, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		tflog.Error(ctx, "Failed to read DELETE response body", map[string]interface{}{
			"error": readErr.Error(),
			"path":  path,
		})
		return readErr
	}

	tflog.Debug(ctx, "DELETE response details", map[string]interface{}{
		"path":        path,
		"status_code": resp.StatusCode,
		"status":      resp.Status,
		"body":        string(bodyBytes),
	})

	if v != nil {
		return json.Unmarshal(bodyBytes, v)
	}

	return nil
}

// DeleteURLEncodedForm performs a DELETE request with application/x-www-form-urlencoded encoding
func (c *Client) DeleteURLEncodedForm(ctx context.Context, path string, formData map[string]interface{}) error {
	resp, err := c.doURLEncodedFormRequest(ctx, "DELETE", path, formData)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

// PostWithQueryParams performs a POST request with parameters in the URL query string (no body)
func (c *Client) PostWithQueryParams(ctx context.Context, path string, params url.Values, v interface{}) error {
	resp, err := c.doQueryParamRequest(ctx, "POST", path, params)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if v != nil {
		bodyBytes, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			return readErr
		}
		tflog.Debug(ctx, "PostWithQueryParams response body", map[string]interface{}{
			"body": string(bodyBytes),
		})
		return json.Unmarshal(bodyBytes, v)
	}
	return nil
}

// PatchWithQueryParams performs a PATCH request with parameters in the URL query string (no body)
func (c *Client) PatchWithQueryParams(ctx context.Context, path string, params url.Values, v interface{}) error {
	resp, err := c.doQueryParamRequest(ctx, "PATCH", path, params)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if v != nil {
		bodyBytes, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			return readErr
		}
		tflog.Debug(ctx, "PatchWithQueryParams response body", map[string]interface{}{
			"body": string(bodyBytes),
		})
		return json.Unmarshal(bodyBytes, v)
	}
	return nil
}

// doQueryParamRequest performs an HTTP request with parameters encoded in the URL query string
func (c *Client) doQueryParamRequest(ctx context.Context, method, path string, params url.Values) (*http.Response, error) {
	u, err := c.resolveURL(path)
	if err != nil {
		return nil, err
	}

	// Merge any existing query params with the provided ones
	existingParams := u.Query()
	for k, vals := range params {
		for _, v := range vals {
			existingParams.Add(k, v)
		}
	}
	u.RawQuery = existingParams.Encode()

	req, err := http.NewRequestWithContext(ctx, method, u.String(), nil)
	if err != nil {
		return nil, err
	}

	if err := c.applyHeadersAndAuth(ctx, req, nil, false); err != nil {
		return nil, err
	}

	tflog.Debug(ctx, "Making query param API request", map[string]interface{}{
		"method":  method,
		"url":     u.String(),
		"headers": redactHeaders(req.Header),
	})

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		bodyBytes, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
		}
		tflog.Debug(ctx, "Query param error response body", map[string]interface{}{
			"body": string(bodyBytes),
		})
		var apiErr APIError
		if err := json.Unmarshal(bodyBytes, &apiErr); err != nil {
			return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
		}
		apiErr.StatusCode = resp.StatusCode
		return nil, &apiErr
	}

	return resp, nil
}

// WaitForOperation waits for a long-running operation to complete
func (c *Client) WaitForOperation(ctx context.Context, operationID string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		var operation struct {
			Status string `json:"status"`
			Error  string `json:"error,omitempty"`
		}

		err := c.Get(ctx, fmt.Sprintf("/api/v1/operations/%s", operationID), &operation)
		if err != nil {
			return err
		}

		switch operation.Status {
		case "completed":
			return nil
		case "failed":
			return fmt.Errorf("operation failed: %s", operation.Error)
		case "running", "pending":
			time.Sleep(5 * time.Second)
			continue
		default:
			return fmt.Errorf("unknown operation status: %s", operation.Status)
		}
	}

	return fmt.Errorf("operation timed out after %v", timeout)
}

// waitBeforeNextPoll pauses between polling attempts. It reports false when the
// context ends or when the deadline leaves no room for another attempt, so
// callers stop instead of sleeping past their own timeout.
func waitBeforeNextPoll(ctx context.Context, interval time.Duration, deadline time.Time) bool {
	if !time.Now().Add(interval).Before(deadline) {
		return false
	}

	select {
	case <-ctx.Done():
		return false
	case <-time.After(interval):
		return true
	}
}
