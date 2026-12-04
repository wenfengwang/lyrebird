package fixture

import (
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
)

type GitHub struct {
	Token        string
	AnthropicKey string
	DatadogAPI   string
	DatadogApp   string
	AWSAccessKey string
	GoogleAccess string
	Server       *httptest.Server
}

func NewGitHub(token string) *GitHub {
	if token == "" {
		token = "ghp_real_fixture"
	}
	f := &GitHub{
		Token:        token,
		AnthropicKey: "sk-ant-real-fixture",
		DatadogAPI:   "dd-api-real-fixture",
		DatadogApp:   "dd-app-real-fixture",
		AWSAccessKey: "AKIALYREBIRDFIXTURE",
		GoogleAccess: "ya29.real.fixture",
	}
	f.Server = httptest.NewTLSServer(http.HandlerFunc(f.serve))
	return f
}

func (f *GitHub) Close() {
	if f.Server != nil {
		f.Server.Close()
	}
}

func (f *GitHub) URL() string {
	return f.Server.URL
}

func (f *GitHub) CertFile() (string, error) {
	file, err := os.CreateTemp("", "lyrebird-fixture-ca-*.pem")
	if err != nil {
		return "", err
	}
	defer file.Close()
	cert := f.Server.Certificate()
	if cert == nil {
		return "", fmt.Errorf("fixture server certificate is nil")
	}
	if _, err := file.Write(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw})); err != nil {
		return "", err
	}
	return file.Name(), nil
}

func (f *GitHub) Transport() http.RoundTripper {
	pool := f.Server.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs
	return &http.Transport{
		TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
			RootCAs:    pool,
		},
		DialContext: (&net.Dialer{}).DialContext,
	}
}

func (f *GitHub) serve(w http.ResponseWriter, r *http.Request) {
	switch r.Host {
	case "api.github.com":
		if r.Header.Get("Authorization") != "token "+f.Token {
			http.Error(w, "bad github authorization", http.StatusUnauthorized)
			return
		}
		f.serveAPI(w, r)
	case "github.com":
		want := "Basic " + base64.StdEncoding.EncodeToString([]byte("x-access-token:"+f.Token))
		if r.Header.Get("Authorization") != want {
			http.Error(w, "bad git authorization", http.StatusUnauthorized)
			return
		}
		f.serveGit(w, r)
	case "api.anthropic.com":
		if r.Header.Get("x-api-key") != f.AnthropicKey {
			http.Error(w, "bad anthropic key", http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"ok": "anthropic"})
	case "api.datadoghq.com":
		if r.Header.Get("DD-API-KEY") != f.DatadogAPI || r.Header.Get("DD-APPLICATION-KEY") != f.DatadogApp {
			http.Error(w, "bad datadog keys", http.StatusUnauthorized)
			return
		}
		if r.URL.Path == "/live" && strings.EqualFold(r.Header.Get("Upgrade"), "lyrebird-stream") {
			f.serveUpgrade(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]bool{"valid": true})
	case "s3.amazonaws.com":
		auth := r.Header.Get("Authorization")
		if !strings.Contains(auth, "Credential="+f.AWSAccessKey+"/") {
			http.Error(w, "bad aws signature "+auth, http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/xml")
		_, _ = io.WriteString(w, `<?xml version="1.0" encoding="UTF-8"?><ListAllMyBucketsResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/"><Owner><ID>fixture</ID><DisplayName>fixture</DisplayName></Owner><Buckets></Buckets></ListAllMyBucketsResult>`)
	case "storage.googleapis.com":
		if r.Header.Get("Authorization") != "Bearer "+f.GoogleAccess {
			http.Error(w, "bad google access token", http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"kind": "storage#buckets", "items": []any{}})
	default:
		http.Error(w, "unexpected fixture host "+r.Host, http.StatusBadGateway)
	}
}

func (f *GitHub) serveAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.URL.Path {
	case "/":
		_ = json.NewEncoder(w).Encode(map[string]string{"current_user_url": "https://api.github.com/user"})
	case "/user":
		_ = json.NewEncoder(w).Encode(map[string]any{
			"login": "lyrebird-fixture",
			"id":    1,
			"type":  "User",
		})
	default:
		_ = json.NewEncoder(w).Encode(map[string]any{
			"path":   r.URL.Path,
			"method": r.Method,
		})
	}
}

func (f *GitHub) serveGit(w http.ResponseWriter, r *http.Request) {
	if strings.HasSuffix(r.URL.Path, "/info/refs") && r.URL.Query().Get("service") == "git-upload-pack" {
		w.Header().Set("Content-Type", "application/x-git-upload-pack-advertisement")
		_, _ = io.WriteString(w, "001e# service=git-upload-pack\n00000000")
		return
	}
	http.Error(w, "fixture git endpoint only implements info/refs", http.StatusNotImplemented)
}

func (f *GitHub) serveUpgrade(w http.ResponseWriter, r *http.Request) {
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "fixture cannot hijack", http.StatusInternalServerError)
		return
	}
	conn, _, err := hijacker.Hijack()
	if err != nil {
		return
	}
	defer conn.Close()
	_, _ = io.WriteString(conn, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: lyrebird-stream\r\nConnection: Upgrade\r\n\r\n")
	_, _ = io.WriteString(conn, "fixture-stream-ok\n")
}
