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
	Token  string
	Server *httptest.Server
}

func NewGitHub(token string) *GitHub {
	if token == "" {
		token = "ghp_real_fixture"
	}
	f := &GitHub{Token: token}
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
