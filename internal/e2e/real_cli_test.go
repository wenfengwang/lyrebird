package e2e

import (
	"context"
	"encoding/base64"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wenfengwang/lyrebird/internal/audit"
	"github.com/wenfengwang/lyrebird/internal/cert"
	"github.com/wenfengwang/lyrebird/internal/client"
	"github.com/wenfengwang/lyrebird/internal/definition"
	"github.com/wenfengwang/lyrebird/internal/fixture"
	"github.com/wenfengwang/lyrebird/internal/proxy"
	"github.com/wenfengwang/lyrebird/internal/store"
)

func TestRealGHAPIThroughWrapper(t *testing.T) {
	ghPath := requireBinary(t, "gh")
	goPath := requireGo(t)
	home := t.TempDir()
	t.Setenv("LYREBIRD_HOME", home)

	server, stop := startFixtureProxy(t, home)
	defer stop()

	run(t, goPath, nil, "run", "./cmd/lyre", "install", "gh", "-real", ghPath, "-proxy", server.URL)
	cmd := exec.Command(filepath.Join(home, "bin", "gh"), "api", "user")
	cmd.Dir = repoRoot(t)
	cmd.Env = append(os.Environ(), "LYREBIRD_HOME="+home, "GH_CONFIG_DIR="+filepath.Join(home, "gh-config"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("gh api user failed: %v\n%s", err, out)
	}
	if got := string(out); !strings.Contains(got, `"login":"lyrebird-fixture"`) {
		t.Fatalf("unexpected gh output: %s", got)
	}
}

func TestGitHTTPSBasicThroughGHPlaceholder(t *testing.T) {
	ghPath := requireBinary(t, "gh")
	gitPath := requireBinary(t, "git")
	goPath := requireGo(t)
	home := t.TempDir()
	t.Setenv("LYREBIRD_HOME", home)

	server, stop := startFixtureProxy(t, home)
	defer stop()

	run(t, goPath, nil, "run", "./cmd/lyre", "install", "gh", "-real", ghPath, "-proxy", server.URL)
	env := append(os.Environ(), "LYREBIRD_HOME="+home, "PATH="+filepath.Join(home, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
	creds := runWithInput(t, filepath.Join(home, "bin", "gh"), env, "protocol=https\nhost=github.com\n\n", "auth", "git-credential", "get")
	if !strings.Contains(creds, "password=ghp_lyrebird_placeholder_") {
		t.Fatalf("gh credential helper did not return placeholder: %s", creds)
	}
	username := valueFromCredentialOutput(creds, "username")
	password := valueFromCredentialOutput(creds, "password")
	header := "Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte(username+":"+password))
	env = append(env,
		"HTTPS_PROXY="+server.URL,
		"HTTP_PROXY="+server.URL,
		"GIT_SSL_CAINFO="+client.CAPath(),
	)
	out := run(t, gitPath, env,
		"-c", "credential.helper=",
		"-c", "http.extraHeader="+header,
		"ls-remote", "https://github.com/wenfengwang/lyrebird.git",
	)
	if out != "" {
		t.Fatalf("fixture git endpoint should return an empty ref list, got %q", out)
	}
}

type fixtureServer struct {
	URL string
}

func startFixtureProxy(t *testing.T, home string) (fixtureServer, func()) {
	t.Helper()
	gh := fixture.NewGitHub("ghp_real_fixture")
	upstream, err := url.Parse(gh.URL())
	if err != nil {
		t.Fatal(err)
	}
	secrets := store.NewMemory()
	secrets.PutToken("github_token", "ghp_real_fixture")
	authority, err := cert.OpenAuthority(filepath.Join(home, "server", "ca.pem"), filepath.Join(home, "server", "ca-key.pem"))
	if err != nil {
		t.Fatal(err)
	}
	handler := &proxy.Handler{
		Tools:     []definition.Tool{definition.MustGet("gh")},
		Store:     secrets,
		Audit:     audit.NewLog(),
		CA:        authority,
		Transport: gh.Transport(),
		Resolve: func(host string) (*url.URL, bool) {
			if host == "api.github.com" || host == "github.com" {
				return upstream, true
			}
			return nil, false
		},
	}
	server := httptest.NewServer(handler)
	return fixtureServer{URL: server.URL}, func() {
		server.Close()
		gh.Close()
	}
}

func run(t *testing.T, bin string, env []string, args ...string) string {
	t.Helper()
	return runWithInput(t, bin, env, "", args...)
}

func runWithInput(t *testing.T, bin string, env []string, input string, args ...string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = repoRoot(t)
	if env != nil {
		cmd.Env = env
	}
	if input != "" {
		cmd.Stdin = strings.NewReader(input)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %s failed: %v\n%s", bin, strings.Join(args, " "), err, out)
	}
	return string(out)
}

func requireBinary(t *testing.T, name string) string {
	t.Helper()
	path, err := exec.LookPath(name)
	if err != nil {
		t.Skipf("%s is not installed", name)
	}
	return path
}

func requireGo(t *testing.T) string {
	t.Helper()
	if path := os.Getenv("GO"); path != "" {
		return path
	}
	if path, err := exec.LookPath("go"); err == nil {
		return path
	}
	if _, err := os.Stat("/home/user/.local/tools/go/bin/go"); err == nil {
		return "/home/user/.local/tools/go/bin/go"
	}
	t.Skip("go is not installed")
	return ""
}

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(wd, "go.mod")); err == nil {
			return wd
		}
		parent := filepath.Dir(wd)
		if parent == wd {
			t.Fatal("could not find repo root")
		}
		wd = parent
	}
}

func valueFromCredentialOutput(output, key string) string {
	for _, line := range strings.Split(output, "\n") {
		k, v, ok := strings.Cut(line, "=")
		if ok && k == key {
			return v
		}
	}
	return ""
}
