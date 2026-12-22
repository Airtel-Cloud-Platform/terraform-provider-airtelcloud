package iamauth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSigning(t *testing.T) {
	c := Credentials{"TESTKEY", "test-secret", "test-token", time.Time{}}
	h, err := SignHeaders("GET", "https://example.test/a%20b?z=two+words&a=2&a=1", nil, c,
		SignOptions{Region: "us-east-1", Service: "cmp-api", RequestID: "test-id", Time: time.Date(2026, 11, 6, 10, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	if h.Get("Authorization") != signingFixture {
		t.Fatalf("signature mismatch: %s", h.Get("Authorization"))
	}
	c.Expiration = time.Now().Add(-time.Minute)
	if _, err := SignHeaders("GET", "https://example.test", nil, c, SignOptions{Service: "iam"}); err == nil {
		t.Fatal("expired credentials accepted")
	}
}

func TestExchangeAndRequest(t *testing.T) {
	var calls int
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		body, _ := io.ReadAll(r.Body)
		if r.URL.Path == "/sts" {
			m := hmac.New(sha256.New, []byte("long-secret"))
			_, _ = m.Write(body)
			if r.Header.Get("X-Signature") != base64.StdEncoding.EncodeToString(m.Sum(nil)) {
				t.Error("invalid STS signature")
			}
			if string(body) != `{"role_acr":"acr:role"}` {
				t.Errorf("unexpected exchange body: %s", body)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"credentials":{"access_key_id":"TESTKEY","secret_access_key":"test-secret","session_token":"test-token","expiration":"2099-01-01T00:00:00Z"}}`)
			return
		}
		if r.Header.Get("Authorization") == "" || r.Header.Get("Cellid") != "cell" || string(body) != `{"x":1}` {
			t.Error("request not signed or body/headers changed")
		}
		now, err := time.Parse("20060102T150405Z", r.Header.Get("X-Apc-Date"))
		if err != nil {
			t.Error(err)
		}
		expected, err := SignHeaders(r.Method, "http://"+r.Host+r.URL.RequestURI(), body,
			Credentials{"TESTKEY", "test-secret", "test-token", time.Time{}},
			SignOptions{Service: "iam", RequestID: r.Header.Get("X-Request-Id"), Time: now, AllowHTTP: true})
		if err != nil || expected.Get("Authorization") != r.Header.Get("Authorization") {
			t.Error("wire request signature mismatch")
		}
		http.Redirect(w, r, "/redirected", http.StatusFound)
	}))
	defer s.Close()
	sts, err := NewSTSClient(s.URL+"/sts", Options{AllowHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	defer sts.Close()
	c, err := sts.AssumeRole(context.Background(), "long-key", "long-secret", "acr:role", "")
	if err != nil {
		t.Fatal(err)
	}
	client, err := NewAuthClient(c, "us-east-1", Options{AllowHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	_, err = client.Request(context.Background(), "POST", s.URL+"/backend", "iam", []byte(`{"x":1}`), http.Header{"Cellid": {"cell"}})
	e, ok := err.(*AuthError)
	if !ok || e.StatusCode != 302 || calls != 2 {
		t.Fatalf("redirect followed or error wrong: calls=%d error=%v", calls, err)
	}
}

func TestInvalidExchangeResponses(t *testing.T) {
	for _, body := range []string{
		`not-json`,
		`{"credentials":{}}`,
		`{"credentials":{"access_key_id":"TESTKEY","secret_access_key":"secret","session_token":"token","expiration":"2000-01-01T00:00:00Z"}}`,
	} {
		t.Run(body, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.WriteString(w, body)
			}))
			defer s.Close()
			sts, err := NewSTSClient(s.URL, Options{AllowHTTP: true})
			if err != nil {
				t.Fatal(err)
			}
			defer sts.Close()
			_, err = sts.AssumeRole(context.Background(), "key", "secret", "acr:role", "")
			if _, ok := err.(*AuthError); !ok {
				t.Fatalf("expected sanitized exchange error, got %v", err)
			}
		})
	}
}

func TestSuccessfulBackendResponse(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	defer s.Close()
	client, err := NewAuthClient(Credentials{"TESTKEY", "secret", "token", time.Time{}}, "", Options{AllowHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	response, err := client.Request(context.Background(), "GET", s.URL, "iam", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil || string(body) != `{"ok":true}` {
		t.Fatalf("unexpected backend body: %s, %v", body, err)
	}
}

func TestGuards(t *testing.T) {
	c := Credentials{"TESTKEY", "secret", "token", time.Time{}}
	client, _ := NewAuthClient(c, "us-east-1", Options{})
	defer client.Close()
	for _, rawURL := range []string{"http://example.test", "https://" + "user" + ":" + "pass" + "@example.test", "https://example.test/#fragment"} {
		if _, err := client.Request(context.Background(), "GET", rawURL, "iam", nil, nil); err == nil {
			t.Fatalf("unsafe URL accepted: %s", rawURL)
		}
	}
	for _, header := range []string{"host", "Authorization", "Cookie", "X-Access-Key", "x-apc-date"} {
		if _, err := client.Request(context.Background(), "GET", "https://example.test", "iam", nil, http.Header{header: {"unsafe"}}); err == nil {
			t.Fatalf("reserved header accepted: %s", header)
		}
	}
	if strings.Contains(c.String(), "secret") || strings.Contains(c.String(), "token") {
		t.Fatal("credentials expose secrets")
	}
}

const signingFixture = "AWS4-HMAC-SHA256 Credential=TESTKEY/20261106/us-east-1/cmp-api/aws4_request, SignedHeaders=host;x-apc-content-sha256;x-apc-date;x-apc-security-token;x-request-id, Signature=c13bfe29a37ee0e7789da3eeac74c0d4b546b0ce1660a13588ceec875d877e59"
