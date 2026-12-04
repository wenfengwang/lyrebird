package proxy

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wenfengwang/lyrebird/internal/audit"
	"github.com/wenfengwang/lyrebird/internal/cert"
	"github.com/wenfengwang/lyrebird/internal/definition"
	"github.com/wenfengwang/lyrebird/internal/routeb"
	"github.com/wenfengwang/lyrebird/internal/store"
)

func TestProxyCredentialPaths(t *testing.T) {
	secrets := store.NewMemory()
	secrets.PutToken("github_token", "ghp_real")
	secrets.PutToken("anthropic_api_key", "sk-ant-real")
	secrets.PutToken("datadog_api_key", "dd-api-real")
	secrets.PutToken("datadog_app_key", "dd-app-real")
	secrets.PutAWS("aws_default", store.AWSCredential{
		AccessKeyID:     "AKIALYREBIRD",
		SecretAccessKey: "aws-real-secret",
	})

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Host {
		case "api.github.com":
			requireHeader(t, r, "Authorization", "token ghp_real")
		case "github.com":
			requireHeader(t, r, "Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte("x-access-token:ghp_real")))
		case "api.anthropic.com":
			requireHeader(t, r, "x-api-key", "sk-ant-real")
		case "api.datadoghq.com":
			requireHeader(t, r, "DD-API-KEY", "dd-api-real")
			requireHeader(t, r, "DD-APPLICATION-KEY", "dd-app-real")
		case "s3.amazonaws.com":
			if got := r.Header.Get("Authorization"); !strings.Contains(got, "AWS4-HMAC-SHA256 Credential=AKIALYREBIRD/") {
				t.Fatalf("Authorization was not re-signed with the real AWS access key: %q", got)
			}
			if strings.Contains(r.Header.Get("Authorization"), "LYREBIRDPLACEHOLDER") {
				t.Fatalf("placeholder AWS access key reached upstream: %q", r.Header.Get("Authorization"))
			}
			requireHeader(t, r, "X-Amz-Date", r.Header.Get("X-Amz-Date"))
		default:
			t.Fatalf("unexpected upstream host %q", r.Host)
		}
		fmt.Fprint(w, "ok")
	}))
	defer upstream.Close()
	upstreamURL, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatal(err)
	}

	auditLog := audit.NewLog()
	proxyServer := httptest.NewServer(&Handler{
		Tools: []definition.Tool{
			definition.MustGet("gh"),
			definition.MustGet("anthropic"),
			definition.MustGet("datadog"),
			definition.MustGet("aws"),
		},
		Store: secrets,
		Audit: auditLog,
		Resolve: func(host string) (*url.URL, bool) {
			return upstreamURL, true
		},
	})
	defer proxyServer.Close()
	proxyURL, err := url.Parse(proxyServer.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)}}

	cases := []struct {
		name    string
		rawURL  string
		headers map[string]string
	}{
		{
			name:   "github header token",
			rawURL: "http://api.github.com/user",
			headers: map[string]string{
				"Authorization": "token ghp_lyrebird_placeholder_000000000000000000000000000000",
			},
		},
		{
			name:   "git basic token",
			rawURL: "http://github.com/org/private-repo.git/info/refs",
			headers: map[string]string{
				"Authorization": "Basic " + base64.StdEncoding.EncodeToString([]byte("x-access-token:placeholder")),
			},
		},
		{
			name:   "custom api key header",
			rawURL: "http://api.anthropic.com/v1/messages",
			headers: map[string]string{
				"x-api-key": "lyrebird_placeholder_anthropic",
			},
		},
		{
			name:   "multiple headers",
			rawURL: "http://api.datadoghq.com/api/v1/validate",
			headers: map[string]string{
				"DD-API-KEY":         "lyrebird_placeholder_dd_api",
				"DD-APPLICATION-KEY": "lyrebird_placeholder_dd_app",
			},
		},
		{
			name:   "aws sigv4 resign",
			rawURL: "http://s3.amazonaws.com/bucket/key",
			headers: map[string]string{
				"Authorization": "AWS4-HMAC-SHA256 Credential=LYREBIRDPLACEHOLDER/20261204/us-east-1/s3/aws4_request, SignedHeaders=host;x-amz-date, Signature=placeholder",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodGet, tc.rawURL, nil)
			if err != nil {
				t.Fatal(err)
			}
			for key, value := range tc.headers {
				req.Header.Set(key, value)
			}
			resp, err := client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("status = %d, want 200", resp.StatusCode)
			}
		})
	}

	if got, want := len(auditLog.Events()), len(cases); got != want {
		t.Fatalf("audit events = %d, want %d", got, want)
	}
	for _, event := range auditLog.Events() {
		if event.Decision != "allow" {
			t.Fatalf("audit event was not allowed: %+v", event)
		}
	}
}

func TestConnectMITMInjectsCredentials(t *testing.T) {
	secrets := store.NewMemory()
	secrets.PutToken("github_token", "ghp_real")

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "api.github.com" {
			t.Fatalf("host = %q, want api.github.com", r.Host)
		}
		requireHeader(t, r, "Authorization", "token ghp_real")
		fmt.Fprint(w, "ok")
	}))
	defer upstream.Close()
	upstreamURL, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	authority, err := cert.OpenAuthority(filepath.Join(dir, "ca.pem"), filepath.Join(dir, "ca-key.pem"))
	if err != nil {
		t.Fatal(err)
	}
	proxyServer := httptest.NewServer(&Handler{
		Tools: []definition.Tool{definition.MustGet("gh")},
		Store: secrets,
		Audit: audit.NewLog(),
		CA:    authority,
		Resolve: func(host string) (*url.URL, bool) {
			return upstreamURL, true
		},
	})
	defer proxyServer.Close()
	proxyURL, err := url.Parse(proxyServer.URL)
	if err != nil {
		t.Fatal(err)
	}
	caPEM, err := os.ReadFile(filepath.Join(dir, "ca.pem"))
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(caPEM) {
		t.Fatal("failed to trust generated CA")
	}
	client := &http.Client{Transport: &http.Transport{
		Proxy: http.ProxyURL(proxyURL),
		TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
			RootCAs:    roots,
		},
	}}

	req, err := http.NewRequest(http.MethodGet, "https://api.github.com/user", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "token placeholder")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
}

func TestConnectMITMInjectsGRPCMetadataOverHTTP2(t *testing.T) {
	secrets := store.NewMemory()
	secrets.PutToken("grpc_token", "grpc-real")

	upstream := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ProtoMajor != 2 {
			t.Fatalf("upstream protocol = %s, want HTTP/2", r.Proto)
		}
		if r.Host != "grpc.lyrebird.test" {
			t.Fatalf("host = %q, want grpc.lyrebird.test", r.Host)
		}
		if r.URL.Path != "/lyrebird.fixture.Echo/Ping" {
			t.Fatalf("path = %q", r.URL.Path)
		}
		requireHeader(t, r, "Authorization", "Bearer grpc-real")
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		if got := testGRPCPayload(body); got != "ping" {
			t.Fatalf("grpc payload = %q, want ping", got)
		}
		w.Header().Set("Content-Type", "application/grpc")
		w.Header().Set("Trailer", "Grpc-Status")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(testGRPCFrame("pong"))
		w.Header().Set("Grpc-Status", "0")
	}))
	upstream.EnableHTTP2 = true
	upstream.StartTLS()
	defer upstream.Close()
	upstreamURL, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	authority, err := cert.OpenAuthority(filepath.Join(dir, "ca.pem"), filepath.Join(dir, "ca-key.pem"))
	if err != nil {
		t.Fatal(err)
	}
	proxyServer := httptest.NewServer(&Handler{
		Tools:     []definition.Tool{definition.MustGet("grpcdemo")},
		Store:     secrets,
		Audit:     audit.NewLog(),
		CA:        authority,
		Transport: upstream.Client().Transport,
		Resolve: func(host string) (*url.URL, bool) {
			return upstreamURL, true
		},
	})
	defer proxyServer.Close()
	proxyURL, err := url.Parse(proxyServer.URL)
	if err != nil {
		t.Fatal(err)
	}
	caPEM, err := os.ReadFile(filepath.Join(dir, "ca.pem"))
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(caPEM) {
		t.Fatal("failed to trust generated CA")
	}
	client := &http.Client{Transport: &http.Transport{
		Proxy: http.ProxyURL(proxyURL),
		TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
			RootCAs:    roots,
			NextProtos: []string{"h2", "http/1.1"},
		},
		ForceAttemptHTTP2: true,
	}}

	req, err := http.NewRequest(http.MethodPost, "https://grpc.lyrebird.test/lyrebird.fixture.Echo/Ping", strings.NewReader(string(testGRPCFrame("ping"))))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/grpc")
	req.Header.Set("TE", "trailers")
	req.Header.Set("Authorization", "Bearer lyrebird-placeholder-grpc")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, body = %s", resp.StatusCode, body)
	}
	if resp.ProtoMajor != 2 {
		t.Fatalf("client protocol = %s, want HTTP/2", resp.Proto)
	}
	if got := testGRPCPayload(body); got != "pong" {
		t.Fatalf("grpc response payload = %q, want pong", got)
	}
	if got := resp.Trailer.Get("Grpc-Status"); got != "0" {
		t.Fatalf("grpc-status = %q, want 0", got)
	}
}

func TestOAuthTokenBindingMintsPlaceholderAndInjectsRealAccessToken(t *testing.T) {
	secrets := store.NewMemory()
	secrets.PutToken("google_access_token", "ya29.real")
	upstreamCalls := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamCalls++
		if r.Host != "storage.googleapis.com" {
			t.Fatalf("unexpected upstream host %q", r.Host)
		}
		requireHeader(t, r, "Authorization", "Bearer ya29.real")
		fmt.Fprint(w, "ok")
	}))
	defer upstream.Close()
	upstreamURL, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatal(err)
	}
	proxyServer := httptest.NewServer(&Handler{
		Tools: []definition.Tool{definition.MustGet("gcloud")},
		Store: secrets,
		Audit: audit.NewLog(),
		Resolve: func(host string) (*url.URL, bool) {
			return upstreamURL, true
		},
	})
	defer proxyServer.Close()
	proxyURL, err := url.Parse(proxyServer.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)}}

	resp, err := client.Post("http://oauth2.googleapis.com/token", "application/x-www-form-urlencoded", strings.NewReader("grant_type=refresh_token&refresh_token=placeholder"))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("status = %d, body = %s", resp.StatusCode, body)
	}
	var token map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
		t.Fatal(err)
	}
	if token["access_token"] != "ya29.lyrebird.placeholder" {
		t.Fatalf("access_token = %v", token["access_token"])
	}
	if upstreamCalls != 0 {
		t.Fatalf("oauth token request reached upstream %d times", upstreamCalls)
	}

	req, err := http.NewRequest(http.MethodGet, "http://storage.googleapis.com/storage/v1/b", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer ya29.lyrebird.placeholder")
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if upstreamCalls != 1 {
		t.Fatalf("upstream calls = %d, want 1", upstreamCalls)
	}
}

func TestProxyRequiresSessionWhenConfigured(t *testing.T) {
	secrets := store.NewMemory()
	secrets.PutToken("github_token", "ghp_real")
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requireHeader(t, r, "Authorization", "token ghp_real")
		fmt.Fprint(w, "ok")
	}))
	defer upstream.Close()
	upstreamURL, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatal(err)
	}
	proxyServer := httptest.NewServer(&Handler{
		Tools:   []definition.Tool{definition.MustGet("gh")},
		Store:   secrets,
		Audit:   audit.NewLog(),
		Session: "session-secret",
		Resolve: func(host string) (*url.URL, bool) {
			return upstreamURL, true
		},
	})
	defer proxyServer.Close()

	proxyURL, err := url.Parse(proxyServer.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)}}
	req, err := http.NewRequest(http.MethodGet, "http://api.github.com/user", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusProxyAuthRequired {
		t.Fatalf("unauthenticated status = %d, want 407", resp.StatusCode)
	}

	proxyURL.User = url.UserPassword("lyre", "session-secret")
	client = &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)}}
	req, err = http.NewRequest(http.MethodGet, "http://api.github.com/user", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("authenticated status = %d, want 200", resp.StatusCode)
	}
}

func TestReadOnlyPolicyDeniesMutatingMethods(t *testing.T) {
	secrets := store.NewMemory()
	secrets.PutToken("github_token", "ghp_real")
	upstreamCalls := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamCalls++
		fmt.Fprint(w, "ok")
	}))
	defer upstream.Close()
	upstreamURL, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatal(err)
	}
	auditLog := audit.NewLog()
	proxyServer := httptest.NewServer(&Handler{
		Tools:    []definition.Tool{definition.MustGet("gh")},
		Store:    secrets,
		Audit:    auditLog,
		ReadOnly: true,
		Resolve: func(host string) (*url.URL, bool) {
			return upstreamURL, true
		},
	})
	defer proxyServer.Close()
	proxyURL, err := url.Parse(proxyServer.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)}}
	req, err := http.NewRequest(http.MethodPost, "http://api.github.com/repos/o/r/issues", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", resp.StatusCode)
	}
	if upstreamCalls != 0 {
		t.Fatalf("upstream calls = %d, want 0", upstreamCalls)
	}
	events := auditLog.Events()
	if len(events) != 1 || events[0].Decision != "deny" || events[0].Method != http.MethodPost {
		t.Fatalf("unexpected audit events: %+v", events)
	}
}

func TestRouteBRunnerAuditsRemoteExecution(t *testing.T) {
	dir := t.TempDir()
	fixture := filepath.Join(dir, "psql-fixture")
	if err := os.WriteFile(fixture, []byte("#!/bin/sh\nprintf 'server-side psql ok\\n'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	oldPath := os.Getenv("PATH")
	t.Setenv("PATH", dir+string(os.PathListSeparator)+oldPath)

	auditLog := audit.NewLog()
	result, err := (&routeb.Runner{Audit: auditLog}).Run(context.Background(), definition.MustGet("psql"), "psql-fixture", "--version")
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(result.Stdout)) != "server-side psql ok" {
		t.Fatalf("stdout = %q", result.Stdout)
	}
	events := auditLog.Events()
	if len(events) != 1 || events[0].Route != string(definition.RouteExec) || events[0].Decision != "allow" {
		t.Fatalf("unexpected audit events: %+v", events)
	}
}

func requireHeader(t *testing.T, r *http.Request, key, want string) {
	t.Helper()
	if got := r.Header.Get(key); got != want {
		t.Fatalf("%s = %q, want %q", key, got, want)
	}
}

func testGRPCFrame(message string) []byte {
	body := []byte(message)
	frame := make([]byte, 5+len(body))
	binary.BigEndian.PutUint32(frame[1:5], uint32(len(body)))
	copy(frame[5:], body)
	return frame
}

func testGRPCPayload(frame []byte) string {
	if len(frame) < 5 || frame[0] != 0 {
		return ""
	}
	size := binary.BigEndian.Uint32(frame[1:5])
	if uint32(len(frame)-5) < size {
		return ""
	}
	return string(frame[5 : 5+size])
}
