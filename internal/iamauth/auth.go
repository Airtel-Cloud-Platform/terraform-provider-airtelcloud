// Package iamauth exchanges STS credentials and signs Cloud IAM's APC SigV4 requests.
package iamauth

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Credentials holds temporary STS credentials returned by AssumeRoleWithAccessKey.
type Credentials struct {
	AccessKeyID     string    `json:"access_key_id"`
	SecretAccessKey string    `json:"secret_access_key"`
	SessionToken    string    `json:"session_token"`
	Expiration      time.Time `json:"expiration"`
}

func (c Credentials) String() string   { return "STSCredentials{redacted}" }
func (c Credentials) GoString() string { return c.String() }

// AuthError represents a sanitized authentication or transport error.
type AuthError struct {
	Message    string
	StatusCode int
	RequestID  string
}

func (e *AuthError) Error() string {
	return fmt.Sprintf("%s (HTTP=%d, request_id=%s)", e.Message, e.StatusCode, e.RequestID)
}

// Options configures HTTP transport behavior for STS and IAM-authenticated requests.
type Options struct {
	AllowHTTP          bool
	InsecureSkipVerify bool
	Timeout            time.Duration
}

// SignOptions configures APC SigV4 request signing.
type SignOptions struct {
	Region    string
	Service   string
	RequestID string
	Time      time.Time
	AllowHTTP bool
}

var scopePattern = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
var headerPattern = regexp.MustCompile("^[!#$%&'*+.^_`|~0-9A-Za-z-]+$")

func text(value, label string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s must not be empty", label)
	}
	for _, c := range value {
		if c < 32 || c == 127 {
			return fmt.Errorf("%s contains control characters", label)
		}
	}
	return nil
}

// ValidateCredentials verifies that STS credentials are well-formed and non-empty.
func ValidateCredentials(c Credentials) error {
	return validateCredentials(c)
}

func validateCredentials(c Credentials) error {
	if !scopePattern.MatchString(c.AccessKeyID) {
		return fmt.Errorf("invalid access key ID")
	}
	if err := text(c.SecretAccessKey, "secret access key"); err != nil {
		return err
	}
	return text(c.SessionToken, "session token")
}

func endpoint(raw string, allowHTTP bool) (*url.URL, error) {
	if err := text(raw, "URL"); err != nil {
		return nil, err
	}
	u, err := url.Parse(raw)
	if err != nil || u == nil || u.Hostname() == "" || u.User != nil ||
		strings.Contains(raw, "#") || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, fmt.Errorf("URL must be HTTP(S), without userinfo or a fragment")
	}
	if u.Scheme == "http" && !allowHTTP {
		return nil, fmt.Errorf("HTTP requires explicit AllowHTTP for trusted QA")
	}
	return u, nil
}

func hash(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

func mac(key []byte, value string) []byte {
	h := hmac.New(sha256.New, key)
	_, _ = h.Write([]byte(value))
	return h.Sum(nil)
}

func encode(value string) string {
	return strings.ReplaceAll(url.QueryEscape(value), "+", "%20")
}

const signedNames = "host;x-apc-content-sha256;x-apc-date;x-apc-security-token;x-request-id"

// SignHeaders signs the final URL and exact body; callers must not change them afterward.
// Host is returned as a header, but Go transports require request.Host to set it on the wire.
func SignHeaders(method, rawURL string, body []byte, credentials Credentials, options SignOptions) (http.Header, error) {
	u, err := endpoint(rawURL, options.AllowHTTP)
	if err != nil {
		return nil, err
	}
	switch method {
	case "GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS":
	default:
		return nil, fmt.Errorf("unsupported HTTP method")
	}
	if err := validateCredentials(credentials); err != nil {
		return nil, err
	}
	if options.Region == "" {
		options.Region = "us-east-1"
	}
	if !scopePattern.MatchString(options.Region) || !scopePattern.MatchString(options.Service) {
		return nil, fmt.Errorf("invalid region or service")
	}
	now := options.Time
	if now.IsZero() {
		now = time.Now()
	}
	now = now.UTC()
	if !credentials.Expiration.IsZero() && !now.Before(credentials.Expiration) {
		return nil, &AuthError{Message: "STS credentials expired; assume the role again"}
	}
	id := options.RequestID
	if id == "" {
		var b [16]byte
		if _, err := rand.Read(b[:]); err != nil {
			return nil, fmt.Errorf("generate request ID: %w", err)
		}
		b[6] = (b[6] & 15) | 64
		b[8] = (b[8] & 63) | 128
		id = fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
	}
	if err := text(id, "request ID"); err != nil {
		return nil, err
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return nil, fmt.Errorf("invalid query encoding")
	}
	keys := make([]string, 0, len(query))
	for key := range query {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var pairs []string
	for _, key := range keys {
		sort.Strings(query[key])
		for _, value := range query[key] {
			pairs = append(pairs, encode(key)+"="+encode(value))
		}
	}
	date, timestamp := now.Format("20060102"), now.Format("20060102T150405Z")
	digest := hash(append(append([]byte{}, []byte(id)...), body...))
	h := http.Header{}
	h.Set("Host", u.Host)
	h.Set("X-Apc-Content-Sha256", digest)
	h.Set("X-Apc-Date", timestamp)
	h.Set("X-Apc-Security-Token", credentials.SessionToken)
	h.Set("X-Request-Id", id)
	var canonicalHeaders strings.Builder
	for _, name := range strings.Split(signedNames, ";") {
		canonicalHeaders.WriteString(name + ":" + strings.Join(strings.Fields(h.Get(name)), " ") + "\n")
	}
	path := u.EscapedPath()
	if path == "" {
		path = "/"
	}
	// APC encodes the escaped path again, preserving slash but encoding percent signs.
	canonicalPath := strings.ReplaceAll(encode(path), "%2F", "/")
	canonical := strings.Join([]string{method, canonicalPath, strings.Join(pairs, "&"), canonicalHeaders.String(), signedNames, digest}, "\n")
	scope := date + "/" + options.Region + "/" + options.Service + "/aws4_request"
	toSign := strings.Join([]string{"AWS4-HMAC-SHA256", timestamp, scope, hash([]byte(canonical))}, "\n")
	key := []byte("AWS4" + credentials.SecretAccessKey)
	for _, part := range []string{date, options.Region, options.Service, "aws4_request"} {
		key = mac(key, part)
	}
	h.Set("Authorization", "AWS4-HMAC-SHA256 Credential="+credentials.AccessKeyID+"/"+scope+
		", SignedHeaders="+signedNames+", Signature="+hex.EncodeToString(mac(key, toSign)))
	return h, nil
}

type transport struct {
	client    *http.Client
	allowHTTP bool
}

func newTransport(options Options) (*transport, error) {
	if options.Timeout < 0 {
		return nil, fmt.Errorf("timeout must not be negative")
	}
	if options.Timeout == 0 {
		options.Timeout = 70 * time.Second
	}
	if options.AllowHTTP {
		log.Print("WARNING: HTTP enabled; credentials exposed in transit; trusted QA only")
	}
	if options.InsecureSkipVerify {
		log.Print("WARNING: TLS certificate verification disabled; QA only")
	}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = nil
	// Go may retry requests on reused connections; fresh connections prevent replay.
	tr.DisableKeepAlives = true
	tr.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS12, InsecureSkipVerify: options.InsecureSkipVerify}
	return &transport{client: &http.Client{
		Transport: tr, Timeout: options.Timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}, allowHTTP: options.AllowHTTP}, nil
}

func (t *transport) Close() { t.client.CloseIdleConnections() }

func (t *transport) send(req *http.Request) (*http.Response, error) {
	// Disable transport replay even on stale reused connections.
	req.GetBody = nil
	res, err := t.client.Do(req)
	if err != nil {
		return nil, &AuthError{Message: "Transport failure; outcome unknown; do not blindly retry", RequestID: req.Header.Get("X-Request-Id")}
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		_ = res.Body.Close()
		return nil, &AuthError{Message: "Request rejected; not retried", StatusCode: res.StatusCode, RequestID: req.Header.Get("X-Request-Id")}
	}
	return res, nil
}

// STSClient exchanges long-term access keys and a role ACR for temporary STS credentials.
type STSClient struct {
	*transport
	url string
}

// NewSTSClient creates a new STS client pointing at the AssumeRoleWithAccessKey URL.
func NewSTSClient(rawURL string, options Options) (*STSClient, error) {
	if _, err := endpoint(rawURL, options.AllowHTTP); err != nil {
		return nil, err
	}
	t, err := newTransport(options)
	if err != nil {
		return nil, err
	}
	return &STSClient{transport: t, url: rawURL}, nil
}

// AssumeRole exchanges accessKey, secretKey, and roleACR for temporary STS credentials.
func (c *STSClient) AssumeRole(ctx context.Context, accessKey, secretKey, roleACR, parentSession string) (Credentials, error) {
	for _, input := range []struct{ value, name string }{
		{accessKey, "long-term access key"}, {secretKey, "long-term secret"}, {roleACR, "role ACR"},
	} {
		if err := text(input.value, input.name); err != nil {
			return Credentials{}, err
		}
	}
	if parentSession != "" {
		if err := text(parentSession, "parent session"); err != nil {
			return Credentials{}, err
		}
	}
	payload := struct {
		Role   string `json:"role_acr"`
		Parent string `json:"session_token,omitempty"`
	}{roleACR, parentSession}
	body, err := json.Marshal(payload)
	if err != nil {
		return Credentials{}, fmt.Errorf("encode STS request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", c.url, bytes.NewReader(body))
	if err != nil {
		return Credentials{}, fmt.Errorf("invalid STS request")
	}
	req.Header.Set("X-Access-Key", accessKey)
	req.Header.Set("X-Signature", base64.StdEncoding.EncodeToString(mac([]byte(secretKey), string(body))))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	res, err := c.send(req)
	if err != nil {
		return Credentials{}, err
	}
	defer func() { _ = res.Body.Close() }()
	var response struct {
		Credentials Credentials `json:"credentials"`
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil || json.Unmarshal(data, &response) != nil || validateCredentials(response.Credentials) != nil ||
		response.Credentials.Expiration.IsZero() || !response.Credentials.Expiration.After(time.Now()) {
		return Credentials{}, &AuthError{Message: "STS returned invalid, incomplete or expired credentials"}
	}
	return response.Credentials, nil
}

// AuthClient signs and sends HTTP requests using APC SigV4 credentials.
type AuthClient struct {
	*transport
	credentials Credentials
	region      string
}

// NewAuthClient creates a new APC SigV4 authenticated HTTP client.
func NewAuthClient(credentials Credentials, region string, options Options) (*AuthClient, error) {
	if err := validateCredentials(credentials); err != nil {
		return nil, err
	}
	if region == "" {
		region = "us-east-1"
	}
	if !scopePattern.MatchString(region) {
		return nil, fmt.Errorf("invalid region")
	}
	t, err := newTransport(options)
	if err != nil {
		return nil, err
	}
	return &AuthClient{transport: t, credentials: credentials, region: region}, nil
}

var reserved = map[string]bool{
	"host": true, "authorization": true, "content-length": true, "transfer-encoding": true,
	"cookie": true, "cookie2": true, "proxy-authorization": true,
	"x-access-key": true, "x-signature": true, "x-request-id": true,
	"x-apc-date": true, "x-apc-security-token": true, "x-apc-content-sha256": true,
}

// Request sends exact bytes to a final URL. Encode JSON/query parameters before calling.
// The caller owns and must close the successful response body.
func (c *AuthClient) Request(ctx context.Context, method, rawURL, service string, body []byte, headers http.Header) (*http.Response, error) {
	for name, values := range headers {
		if !headerPattern.MatchString(name) || reserved[strings.ToLower(name)] {
			return nil, fmt.Errorf("invalid or SDK-managed request header: %s", name)
		}
		for _, value := range values {
			if err := text(value, "header value"); err != nil {
				return nil, err
			}
		}
	}
	ownedBody := append([]byte(nil), body...)
	signing, err := SignHeaders(method, rawURL, ownedBody, c.credentials, SignOptions{Region: c.region, Service: service, AllowHTTP: c.allowHTTP})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, bytes.NewReader(ownedBody))
	if err != nil {
		return nil, fmt.Errorf("invalid backend request")
	}
	req.Header = headers.Clone()
	if req.Header == nil {
		req.Header = http.Header{}
	}
	for name, values := range signing {
		req.Header[name] = values
	}
	req.Host = signing.Get("Host")
	req.Header.Del("Host")
	return c.send(req)
}
