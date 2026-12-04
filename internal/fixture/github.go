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
	GRPCToken    string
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
		GRPCToken:    "grpc-real-fixture",
	}
	f.Server = httptest.NewUnstartedServer(http.HandlerFunc(f.serve))
	f.Server.EnableHTTP2 = true
	f.Server.StartTLS()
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
	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS12,
		RootCAs:    pool,
	}
	h1 := &http.Transport{
		TLSClientConfig: tlsConfig.Clone(),
		DialContext:     (&net.Dialer{}).DialContext,
	}
	h2 := &http.Transport{
		TLSClientConfig:   tlsConfig.Clone(),
		DialContext:       (&net.Dialer{}).DialContext,
		ForceAttemptHTTP2: true,
	}
	return roundTripperFunc(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Upgrade") != "" {
			return h1.RoundTrip(r)
		}
		return h2.RoundTrip(r)
	})
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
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
	case "grpc.lyrebird.test":
		f.serveGRPC(w, r)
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

func (f *GitHub) serveGRPC(w http.ResponseWriter, r *http.Request) {
	if r.ProtoMajor != 2 {
		http.Error(w, "gRPC fixture requires HTTP/2", http.StatusHTTPVersionNotSupported)
		return
	}
	if r.Method != http.MethodPost || r.URL.Path != "/lyrebird.fixture.Echo/Ping" {
		http.Error(w, "unexpected gRPC method", http.StatusNotFound)
		return
	}
	if r.Header.Get("Authorization") != "Bearer "+f.GRPCToken {
		http.Error(w, "bad grpc authorization", http.StatusUnauthorized)
		return
	}
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/grpc") {
		http.Error(w, "bad grpc content type", http.StatusUnsupportedMediaType)
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if got := grpcPayload(body); got != "ping" {
		http.Error(w, "bad grpc payload "+got, http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/grpc")
	w.Header().Set("Trailer", "Grpc-Status")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(grpcFrame("pong"))
	w.Header().Set("Grpc-Status", "0")
}

func grpcPayload(frame []byte) string {
	if len(frame) < 5 || frame[0] != 0 {
		return ""
	}
	size := int(frame[1])<<24 | int(frame[2])<<16 | int(frame[3])<<8 | int(frame[4])
	if size < 0 || len(frame)-5 < size {
		return ""
	}
	return string(frame[5 : 5+size])
}

func grpcFrame(message string) []byte {
	body := []byte(message)
	return append([]byte{0, byte(len(body) >> 24), byte(len(body) >> 16), byte(len(body) >> 8), byte(len(body))}, body...)
}
