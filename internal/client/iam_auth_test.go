package client

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Airtel-Cloud-Platform/terraform-provider-airtelcloud/internal/iamauth"
	"github.com/Airtel-Cloud-Platform/terraform-provider-airtelcloud/internal/models"
)

func verifyAPCSigV4(t *testing.T, r *http.Request, body []byte, creds iamauth.Credentials, region, service string) {
	t.Helper()

	if got := r.Header.Get("Ce-Auth"); got != "" {
		t.Errorf("expected no Ce-Auth header in IAM mode, got %q", got)
	}
	if r.Header.Get("Authorization") == "" {
		t.Fatalf("missing Authorization header on %s %s", r.Method, r.URL.RequestURI())
	}
	ts, err := time.Parse("20060102T150405Z", r.Header.Get("X-Apc-Date"))
	if err != nil {
		t.Fatalf("invalid X-Apc-Date %q: %v", r.Header.Get("X-Apc-Date"), err)
	}
	rawURL := "http://" + r.Host + r.URL.RequestURI()
	expected, err := iamauth.SignHeaders(r.Method, rawURL, body, creds, iamauth.SignOptions{
		Region:    region,
		Service:   service,
		RequestID: r.Header.Get("X-Request-Id"),
		Time:      ts,
		AllowHTTP: true,
	})
	if err != nil {
		t.Fatalf("recompute SignHeaders failed: %v", err)
	}
	if got, want := r.Header.Get("Authorization"), expected.Get("Authorization"); got != want {
		t.Errorf("Authorization mismatch for %s %s:\n got: %s\nwant: %s", r.Method, rawURL, got, want)
	}
	if got, want := r.Header.Get("X-Apc-Content-Sha256"), expected.Get("X-Apc-Content-Sha256"); got != want {
		t.Errorf("X-Apc-Content-Sha256 mismatch: got %q, want %q", got, want)
	}
	if got, want := r.Header.Get("X-Apc-Security-Token"), creds.SessionToken; got != want {
		t.Errorf("X-Apc-Security-Token mismatch: got %q, want %q", got, want)
	}
}

func TestNewClient_LegacyCeAuthUnchanged(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Ce-Auth") == "" {
			t.Error("expected Ce-Auth header in legacy mode")
		}
		if r.Header.Get("Authorization") != "" {
			t.Errorf("unexpected Authorization header in legacy mode: %q", r.Header.Get("Authorization"))
		}
		if r.Header.Get("Cellid") != "" {
			t.Errorf("unexpected Cellid header in legacy mode: %q", r.Header.Get("Cellid"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer ts.Close()

	c, err := NewClient(ts.URL, "legacy-key", "legacy-secret", "north", "org1", "proj1", "")
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	var out map[string]bool
	if err := c.Get(context.Background(), "/v1/ping", &out); err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if !out["ok"] {
		t.Fatalf("unexpected response: %+v", out)
	}
}

func TestNewClientWithIAM_DirectSTS_AllRequestTypesAndBasePath(t *testing.T) {
	creds := iamauth.Credentials{
		AccessKeyID:     "STSKEY123",
		SecretAccessKey: "sts-secret-value",
		SessionToken:    "sts-session-token",
	}

	var seenPaths []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		seenPaths = append(seenPaths, r.Method+" "+r.URL.RequestURI())

		verifyAPCSigV4(t, r, body, creds, "us-east-1", "cmp-api")

		if got := r.Header.Get("Cellid"); got != "cell-project-fallback" {
			t.Errorf("Cellid = %q, want %q", got, "cell-project-fallback")
		}
		if got := r.Header.Get("Ce-Region"); got != "north" {
			t.Errorf("Ce-Region = %q, want %q", got, "north")
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer ts.Close()

	// Include gateway prefix /cmp-api in BaseURL to verify path preservation.
	c, err := NewClientWithIAM(
		ts.URL+"/cmp-api",
		creds.AccessKeyID,
		creds.SecretAccessKey,
		"north",
		"tenant-123",
		"cell-project-fallback",
		"",
		&IAMAuthConfig{
			SessionToken: creds.SessionToken,
			AllowHTTP:    true,
		},
	)
	if err != nil {
		t.Fatalf("NewClientWithIAM() error = %v", err)
	}

	ctx := context.Background()
	var out map[string]bool

	if err := c.Get(ctx, "/api/v1/dbaas/postgres?offset=0&limit=10", &out); err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if err := c.Post(ctx, "/api/v1/vpc", map[string]any{"name": "vpc-1"}, &out); err != nil {
		t.Fatalf("Post() error = %v", err)
	}
	if err := c.PostForm(ctx, "/api/v1/vm", map[string]any{"name": "vm-1", "count": 2}, &out); err != nil {
		t.Fatalf("PostForm() error = %v", err)
	}
	if err := c.PostURLEncodedForm(ctx, "/api/v1/subnet", map[string]any{"name": "sub-1"}, &out); err != nil {
		t.Fatalf("PostURLEncodedForm() error = %v", err)
	}
	if err := c.PostWithQueryParams(ctx, "/api/v1/volume?existing=1", url.Values{"size": {"100"}}, &out); err != nil {
		t.Fatalf("PostWithQueryParams() error = %v", err)
	}

	wantPrefixes := []string{
		"GET /cmp-api/api/v1/dbaas/postgres?offset=0&limit=10",
		"POST /cmp-api/api/v1/vpc",
		"POST /cmp-api/api/v1/vm",
		"POST /cmp-api/api/v1/subnet",
		"POST /cmp-api/api/v1/volume?",
	}
	if len(seenPaths) != len(wantPrefixes) {
		t.Fatalf("got %d requests (%v), want %d", len(seenPaths), seenPaths, len(wantPrefixes))
	}
	for i, want := range wantPrefixes {
		if !strings.HasPrefix(seenPaths[i], want) {
			t.Errorf("request[%d] = %q, want prefix %q", i, seenPaths[i], want)
		}
	}
}

func TestNewClientWithIAM_AssumeRoleCachingAndAutoRefresh(t *testing.T) {
	var stsCalls atomic.Int32
	var mu sync.Mutex
	fakeNow := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.URL.Path == "/sts/assume-role" {
			callNum := stsCalls.Add(1)
			mac := hmac.New(sha256.New, []byte("long-term-secret"))
			_, _ = mac.Write(body)
			if got, want := r.Header.Get("X-Signature"), base64.StdEncoding.EncodeToString(mac.Sum(nil)); got != want {
				t.Errorf("STS X-Signature mismatch: got %q, want %q", got, want)
			}
			if got := r.Header.Get("X-Access-Key"); got != "long-term-key" {
				t.Errorf("STS X-Access-Key = %q, want long-term-key", got)
			}

			// Return credentials expiring 10 minutes in the future relative to real clock
			// (STSClient validates Expiration.After(time.Now())).
			exp := time.Now().UTC().Add(10 * time.Minute)
			resp := map[string]any{
				"credentials": map[string]any{
					"access_key_id":     fmt.Sprintf("STSKEY_%d", callNum),
					"secret_access_key": fmt.Sprintf("sts-secret-%d", callNum),
					"session_token":     fmt.Sprintf("sts-token-%d", callNum),
					"expiration":        exp.Format(time.RFC3339),
				},
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)
			return
		}

		// Verify explicit CellID overrides ProjectName.
		if got := r.Header.Get("Cellid"); got != "explicit-cell-uuid" {
			t.Errorf("Cellid = %q, want explicit-cell-uuid", got)
		}
		callNum := stsCalls.Load()
		creds := iamauth.Credentials{
			AccessKeyID:     fmt.Sprintf("STSKEY_%d", callNum),
			SecretAccessKey: fmt.Sprintf("sts-secret-%d", callNum),
			SessionToken:    fmt.Sprintf("sts-token-%d", callNum),
		}
		verifyAPCSigV4(t, r, body, creds, "ap-south-1", "iam")
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer ts.Close()

	c, err := NewClientWithIAM(
		ts.URL,
		"long-term-key",
		"long-term-secret",
		"north",
		"org-1",
		"proj-1",
		"",
		&IAMAuthConfig{
			STSEndpoint:   ts.URL + "/sts/assume-role",
			RoleACR:       "acr:apc:iam::123:role/terraform",
			CellID:        "explicit-cell-uuid",
			AuthRegion:    "ap-south-1",
			AuthService:   "iam",
			AllowHTTP:     true,
			RefreshMargin: 2 * time.Minute,
		},
	)
	if err != nil {
		t.Fatalf("NewClientWithIAM() error = %v", err)
	}

	// Control session clock for deterministic refresh testing.
	c.iamAuth.nowFn = func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return fakeNow
	}
	mu.Lock()
	fakeNow = time.Now().UTC()
	mu.Unlock()

	ctx := context.Background()
	var out map[string]bool

	// First request triggers AssumeRole (call 1).
	if err := c.Get(ctx, "/api/v1/test", &out); err != nil {
		t.Fatalf("first Get() error = %v", err)
	}
	if got := stsCalls.Load(); got != 1 {
		t.Fatalf("stsCalls = %d, want 1", got)
	}

	// Concurrent requests across shallow copies (WithAvailabilityZone, WithSubnetID)
	// must reuse cached STS credentials without calling AssumeRole again.
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			scoped := c.WithAvailabilityZone("N1").WithSubnetID(fmt.Sprintf("sub-%d", idx))
			var resp map[string]bool
			if err := scoped.Get(ctx, "/api/v1/test", &resp); err != nil {
				t.Errorf("concurrent Get(%d) error = %v", idx, err)
			}
		}(i)
	}
	wg.Wait()

	if got := stsCalls.Load(); got != 1 {
		t.Fatalf("expected cached credentials to be reused across shallow copies, got stsCalls=%d", got)
	}

	// Advance clock into the refresh margin (9 minutes -> 1 minute before expiry).
	mu.Lock()
	fakeNow = fakeNow.Add(9 * time.Minute)
	mu.Unlock()

	if err := c.Get(ctx, "/api/v1/test", &out); err != nil {
		t.Fatalf("refreshed Get() error = %v", err)
	}
	if got := stsCalls.Load(); got != 2 {
		t.Fatalf("expected STS refresh near expiry, got stsCalls=%d, want 2", got)
	}
}

func TestNewClientWithIAM_PreservesAPIErrorAndNotFound(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"message":"VPC not found","code":404}`)
	}))
	defer ts.Close()

	c, err := NewClientWithIAM(ts.URL, "STSKEY", "sts-secret", "north", "org", "proj", "", &IAMAuthConfig{
		SessionToken: "sts-token",
		AllowHTTP:    true,
	})
	if err != nil {
		t.Fatalf("NewClientWithIAM() error = %v", err)
	}

	var out map[string]any
	err = c.Get(context.Background(), "/api/v1/vpc/missing", &out)
	if err == nil {
		t.Fatal("expected error for 404 response")
	}
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusNotFound || apiErr.Message != "VPC not found" {
		t.Fatalf("unexpected APIError: %+v", apiErr)
	}
}

func TestNewClientWithIAM_ValidationGuards(t *testing.T) {
	tests := []struct {
		name     string
		endpoint string
		cfg      *IAMAuthConfig
	}{
		{
			name:     "http endpoint blocked without allow_http",
			endpoint: "http://qa.example.test/cmp-api",
			cfg:      &IAMAuthConfig{SessionToken: "tok"},
		},
		{
			name:     "sts_endpoint without role_acr",
			endpoint: "https://api.example.test",
			cfg:      &IAMAuthConfig{STSEndpoint: "https://sts.example.test/assume"},
		},
		{
			name:     "role_acr without sts_endpoint",
			endpoint: "https://api.example.test",
			cfg:      &IAMAuthConfig{RoleACR: "acr:role"},
		},
		{
			name:     "empty IAM config",
			endpoint: "https://api.example.test",
			cfg:      &IAMAuthConfig{},
		},
		{
			name:     "expired direct STS credentials",
			endpoint: "https://api.example.test",
			cfg: &IAMAuthConfig{
				SessionToken:         "tok",
				CredentialExpiration: time.Now().Add(-time.Minute),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewClientWithIAM(tc.endpoint, "TESTKEY", "test-secret", "north", "", "", "", tc.cfg); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestRedactHeaders(t *testing.T) {
	orig := http.Header{
		"Authorization":        {"AWS4-HMAC-SHA256 secret"},
		"Ce-Auth":              {"key.123.sig"},
		"X-Apc-Security-Token": {"session-secret"},
		"X-Access-Key":         {"ak"},
		"X-Signature":          {"sig"},
		"Cellid":               {"cell-123"},
		"Ce-Region":            {"north"},
	}

	redacted := redactHeaders(orig)

	for _, secretHeader := range []string{"Authorization", "Ce-Auth", "X-Apc-Security-Token", "X-Access-Key", "X-Signature"} {
		if got := redacted.Get(secretHeader); got != "***REDACTED***" {
			t.Errorf("header %s = %q, want ***REDACTED***", secretHeader, got)
		}
	}
	if got := redacted.Get("Cellid"); got != "cell-123" {
		t.Errorf("Cellid = %q, want cell-123", got)
	}
	// Ensure original headers were not mutated.
	if got := orig.Get("Authorization"); got != "AWS4-HMAC-SHA256 secret" {
		t.Errorf("original Authorization header was mutated: %q", got)
	}
}

func TestComputeActionNameQueryParamsAndSigning(t *testing.T) {
	creds := iamauth.Credentials{
		AccessKeyID:     "ACSUACONACVGFUR3CBYY",
		SecretAccessKey: "sts-secret-key",
		SessionToken:    "sts-session-token",
		Expiration:      time.Now().Add(time.Hour),
	}

	var seenActions []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		verifyAPCSigV4(t, r, body, creds, "us-east-1", "cmp-api")
		seenActions = append(seenActions, r.Method+" "+r.URL.Path+"?actionName="+r.URL.Query().Get("actionName"))

		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/computes/"):
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode([]models.Compute{{ID: "vm-1", Status: "ACTIVE"}})
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/computes/vm-1/"):
			_ = json.NewEncoder(w).Encode(models.Compute{ID: "vm-1", Status: "ACTIVE"})
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/computes/"):
			_ = json.NewEncoder(w).Encode([]models.Compute{{ID: "vm-1", Status: "ACTIVE"}})
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.RequestURI())
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	c, err := NewClientWithIAM(
		ts.URL+"/cmp-api",
		creds.AccessKeyID,
		creds.SecretAccessKey,
		"dev",
		"263092416090",
		"3d4187ae-5a01-8a1a-b03d-14d7e334b0bf",
		"38b635d1-6cb8-49af-90b5-ab66d32dff0e",
		&IAMAuthConfig{
			SessionToken:         creds.SessionToken,
			CredentialExpiration: creds.Expiration,
			AllowHTTP:            true,
		},
	)
	if err != nil {
		t.Fatalf("NewClientWithIAM() error = %v", err)
	}

	ctx := context.Background()
	if _, err := c.CreateCompute(ctx, &models.CreateComputeRequest{InstanceName: "tf-test", OSType: "linux"}); err != nil {
		t.Fatalf("CreateCompute() error = %v", err)
	}
	if _, err := c.GetCompute(ctx, "vm-1"); err != nil {
		t.Fatalf("GetCompute() error = %v", err)
	}
	if _, err := c.ListComputes(ctx); err != nil {
		t.Fatalf("ListComputes() error = %v", err)
	}

	want := []string{
		"POST /cmp-api/api/v2.1/computes/domain/263092416090/project/3d4187ae-5a01-8a1a-b03d-14d7e334b0bf/computes/?actionName=vm:CreateInstances",
		"GET /cmp-api/api/v2.1/computes/domain/263092416090/project/3d4187ae-5a01-8a1a-b03d-14d7e334b0bf/computes/vm-1/?actionName=vm:ListInstances",
		"GET /cmp-api/api/v2.1/computes/domain/263092416090/project/3d4187ae-5a01-8a1a-b03d-14d7e334b0bf/computes/?actionName=vm:ListInstances",
	}
	if len(seenActions) != len(want) {
		t.Fatalf("recorded %d requests (%v), want %d", len(seenActions), seenActions, len(want))
	}
	for i := range want {
		if seenActions[i] != want[i] {
			t.Errorf("request[%d] = %q, want %q", i, seenActions[i], want[i])
		}
	}
}
