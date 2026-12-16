package client

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/Airtel-Cloud-Platform/terraform-provider-airtelcloud/internal/iamauth"
)

const (
	defaultIAMAuthRegion    = "us-east-1"
	defaultIAMAuthService   = "cmp-api"
	defaultIAMRefreshMargin = 2 * time.Minute

	actionVMListInstances   = "vm:ListInstances"
	actionVMCreateInstances = "vm:CreateInstances"
)

// withActionName appends the Cloud IAM actionName query parameter to path.
func withActionName(path, actionName string) string {
	if actionName == "" {
		return path
	}
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	return path + sep + "actionName=" + url.QueryEscape(actionName)
}

// IAMAuthConfig configures Cloud IAM APC SigV4 authentication for the API client.
//
// Two authentication modes are supported:
//  1. AssumeRole: STSEndpoint + RoleACR (uses Client.APIKey and Client.APISecret
//     as the long-term access key pair, with optional SessionToken as a parent
//     session token). STS credentials are cached and refreshed automatically
//     before expiration.
//  2. Direct STS: SessionToken without STSEndpoint/RoleACR (uses Client.APIKey
//     and Client.APISecret as the temporary STS access_key_id and
//     secret_access_key, with optional CredentialExpiration).
type IAMAuthConfig struct {
	STSEndpoint          string
	RoleACR              string
	SessionToken         string
	CredentialExpiration time.Time
	AuthRegion           string
	AuthService          string
	CellID               string
	AllowHTTP            bool
	InsecureSkipVerify   bool
	RefreshMargin        time.Duration
}

// iamAuthSession holds shared IAM credentials and STS refresh state.
// Stored by pointer on Client so shallow copies (WithSubnetID, WithAvailabilityZone)
// share the same mutex and cached STS credentials safely.
type iamAuthSession struct {
	mu            sync.Mutex
	cfg           IAMAuthConfig
	accessKey     string
	secretKey     string
	stsClient     *iamauth.STSClient
	creds         iamauth.Credentials
	hasCreds      bool
	refreshMargin time.Duration
	nowFn         func() time.Time
}

func newIAMAuthSession(apiKey, apiSecret string, cfg IAMAuthConfig) (*iamAuthSession, error) {
	hasSTS := cfg.STSEndpoint != ""
	hasRole := cfg.RoleACR != ""
	if hasSTS != hasRole {
		return nil, fmt.Errorf("both sts_endpoint and role_acr must be set together for STS AssumeRole authentication")
	}
	if !hasSTS && cfg.SessionToken == "" {
		return nil, fmt.Errorf("IAM auth requires either (sts_endpoint and role_acr) or session_token")
	}

	if cfg.AuthRegion == "" {
		cfg.AuthRegion = defaultIAMAuthRegion
	}
	if cfg.AuthService == "" {
		cfg.AuthService = defaultIAMAuthService
	}
	refreshMargin := cfg.RefreshMargin
	if refreshMargin <= 0 {
		refreshMargin = defaultIAMRefreshMargin
	}

	session := &iamAuthSession{
		cfg:           cfg,
		accessKey:     apiKey,
		secretKey:     apiSecret,
		refreshMargin: refreshMargin,
		nowFn:         time.Now,
	}

	if hasSTS {
		stsClient, err := iamauth.NewSTSClient(cfg.STSEndpoint, iamauth.Options{
			AllowHTTP:          cfg.AllowHTTP,
			InsecureSkipVerify: cfg.InsecureSkipVerify,
		})
		if err != nil {
			return nil, fmt.Errorf("invalid STS configuration: %w", err)
		}
		session.stsClient = stsClient
		return session, nil
	}

	creds := iamauth.Credentials{
		AccessKeyID:     apiKey,
		SecretAccessKey: apiSecret,
		SessionToken:    cfg.SessionToken,
		Expiration:      cfg.CredentialExpiration,
	}
	if err := iamauth.ValidateCredentials(creds); err != nil {
		return nil, fmt.Errorf("invalid STS credentials: %w", err)
	}
	if !creds.Expiration.IsZero() && !session.now().Before(creds.Expiration) {
		return nil, &iamauth.AuthError{Message: "STS credentials expired; assume the role again"}
	}
	session.creds = creds
	session.hasCreds = true
	return session, nil
}

func (s *iamAuthSession) now() time.Time {
	if s.nowFn != nil {
		return s.nowFn()
	}
	return time.Now()
}

func (s *iamAuthSession) credentials(ctx context.Context) (iamauth.Credentials, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.stsClient == nil {
		return s.creds, nil
	}

	if s.hasCreds && (s.creds.Expiration.IsZero() || s.now().Add(s.refreshMargin).Before(s.creds.Expiration)) {
		return s.creds, nil
	}

	creds, err := s.stsClient.AssumeRole(ctx, s.accessKey, s.secretKey, s.cfg.RoleACR, s.cfg.SessionToken)
	if err != nil {
		return iamauth.Credentials{}, fmt.Errorf("STS assume role failed: %w", err)
	}
	s.creds = creds
	s.hasCreds = true
	return creds, nil
}

func (s *iamAuthSession) signRequest(ctx context.Context, req *http.Request, body []byte) error {
	creds, err := s.credentials(ctx)
	if err != nil {
		return err
	}

	signing, err := iamauth.SignHeaders(req.Method, req.URL.String(), body, creds, iamauth.SignOptions{
		Region:    s.cfg.AuthRegion,
		Service:   s.cfg.AuthService,
		Time:      s.now(),
		AllowHTTP: s.cfg.AllowHTTP,
	})
	if err != nil {
		return fmt.Errorf("sign IAM request: %w", err)
	}

	for name, values := range signing {
		req.Header[name] = values
	}
	req.Host = signing.Get("Host")
	req.Header.Del("Host")
	// Prevent net/http transport replay with a reused X-Request-Id.
	req.GetBody = nil
	return nil
}

func newIAMHTTPClient(baseURL *url.URL, cfg *IAMAuthConfig) (*http.Client, error) {
	if baseURL == nil || baseURL.Hostname() == "" || baseURL.User != nil ||
		baseURL.Fragment != "" || (baseURL.Scheme != "https" && baseURL.Scheme != "http") {
		return nil, fmt.Errorf("API endpoint must be HTTP(S) without userinfo or fragment")
	}
	if baseURL.Scheme == "http" && !cfg.AllowHTTP {
		return nil, fmt.Errorf("HTTP API endpoint requires allow_http=true (trusted QA only)")
	}

	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.DisableKeepAlives = true
	tr.TLSClientConfig = &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: cfg.InsecureSkipVerify,
	}

	return &http.Client{
		Timeout:   120 * time.Second,
		Transport: tr,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}, nil
}

var sensitiveHeaders = map[string]struct{}{
	"authorization":        {},
	"ce-auth":              {},
	"x-apc-security-token": {},
	"x-access-key":         {},
	"x-signature":          {},
	"cookie":               {},
	"cookie2":              {},
	"proxy-authorization":  {},
}

// redactHeaders returns a shallow copy of h with authentication headers masked
// so secrets never appear in provider debug logs.
func redactHeaders(h http.Header) http.Header {
	if h == nil {
		return nil
	}
	redacted := make(http.Header, len(h))
	for k, vals := range h {
		if _, secret := sensitiveHeaders[strings.ToLower(k)]; secret {
			redacted[k] = []string{"***REDACTED***"}
			continue
		}
		cp := make([]string, len(vals))
		copy(cp, vals)
		redacted[k] = cp
	}
	return redacted
}
