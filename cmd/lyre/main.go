package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/wenfengwang/lyrebird/internal/audit"
	"github.com/wenfengwang/lyrebird/internal/cert"
	"github.com/wenfengwang/lyrebird/internal/client"
	"github.com/wenfengwang/lyrebird/internal/definition"
	"github.com/wenfengwang/lyrebird/internal/proxy"
	"github.com/wenfengwang/lyrebird/internal/routeb"
	"github.com/wenfengwang/lyrebird/internal/store"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "definitions":
		definitions()
	case "env":
		env(os.Args[2:])
	case "login":
		login(os.Args[2:])
	case "install":
		install(os.Args[2:])
	case "exec":
		execRoute(os.Args[2:])
	case "serve":
		serve(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
}

func definitions() {
	tools := definition.Builtins()
	names := make([]string, 0, len(tools))
	for name := range tools {
		names = append(names, name)
	}
	sort.Strings(names)
	ordered := make([]definition.Tool, 0, len(names))
	for _, name := range names {
		ordered = append(ordered, tools[name])
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(ordered); err != nil {
		log.Fatal(err)
	}
}

func env(args []string) {
	fs := flag.NewFlagSet("env", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: lyre env <tool>")
	}
	_ = fs.Parse(args)
	if fs.NArg() != 1 {
		fs.Usage()
		os.Exit(2)
	}
	tool := definition.MustGet(fs.Arg(0))
	keys := make([]string, 0, len(tool.Placeholder.Env))
	for key := range tool.Placeholder.Env {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		fmt.Printf("export %s=%q\n", key, tool.Placeholder.Env[key])
	}
}

func login(args []string) {
	var credentials repeatedFlag
	fs := flag.NewFlagSet("login", flag.ExitOnError)
	token := fs.String("token", "", "token value for tools with one token credential")
	tokenStdin := fs.Bool("token-stdin", false, "read token value for tools with one token credential from stdin")
	awsValue := fs.String("aws", "", "AWS credential as access_key:secret_key[:session_token]")
	fs.Var(&credentials, "credential", "credential in name=value form; repeatable")
	storePath := fs.String("store", client.ServerStorePath(), "server credential store path")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: lyre login <tool> [-token value] [-credential name=value] [-aws access:secret[:session]]")
	}
	toolName, parseArgs := splitToolArg(args)
	_ = fs.Parse(parseArgs)
	if toolName == "" {
		if fs.NArg() != 1 {
			fs.Usage()
			os.Exit(2)
		}
		toolName = fs.Arg(0)
	}
	if fs.NArg() > 1 {
		fs.Usage()
		os.Exit(2)
	}
	tool := definition.MustGet(toolName)
	secrets, err := store.OpenFile(*storePath)
	if err != nil {
		log.Fatal(err)
	}

	for _, item := range credentials {
		name, value, ok := strings.Cut(item, "=")
		if !ok || name == "" {
			log.Fatalf("invalid -credential %q; want name=value", item)
		}
		if err := secrets.PutToken(name, value); err != nil {
			log.Fatal(err)
		}
	}
	if *tokenStdin {
		if *token != "" {
			log.Fatal("use either -token or -token-stdin, not both")
		}
		value, err := readSecretFromStdin()
		if err != nil {
			log.Fatal(err)
		}
		*token = value
	}
	if *token != "" {
		name, err := singleTokenCredential(tool)
		if err != nil {
			log.Fatal(err)
		}
		if err := secrets.PutToken(name, *token); err != nil {
			log.Fatal(err)
		}
	}
	if *awsValue != "" {
		name, err := singleAWSCredential(tool)
		if err != nil {
			log.Fatal(err)
		}
		credential, err := parseAWSCredential(*awsValue)
		if err != nil {
			log.Fatal(err)
		}
		if err := secrets.PutAWS(name, credential); err != nil {
			log.Fatal(err)
		}
	}
	fmt.Fprintf(os.Stderr, "stored credentials for %s in %s\n", tool.Name, *storePath)
}

func install(args []string) {
	fs := flag.NewFlagSet("install", flag.ExitOnError)
	binDir := fs.String("bin-dir", client.BinDir(), "wrapper install directory")
	realPath := fs.String("real", "", "path to the real tool binary")
	proxyURL := fs.String("proxy", "http://127.0.0.1:8181", "Lyrebird proxy URL")
	caPath := fs.String("ca", client.CAPath(), "Lyrebird CA certificate path")
	caKeyPath := fs.String("ca-key", client.CAKeyPath(), "Lyrebird CA private key path")
	sessionPath := fs.String("session", client.SessionTokenPath(), "client proxy session token path")
	sessionTokenFlag := fs.String("session-token", "", "proxy session token to bake into the wrapper")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: lyre install <tool> [-real /path/to/tool]")
	}
	toolName, parseArgs := splitToolArg(args)
	_ = fs.Parse(parseArgs)
	if toolName == "" {
		if fs.NArg() != 1 {
			fs.Usage()
			os.Exit(2)
		}
		toolName = fs.Arg(0)
	}
	if fs.NArg() > 1 {
		fs.Usage()
		os.Exit(2)
	}
	tool := definition.MustGet(toolName)
	real := *realPath
	if real == "" {
		found, err := findRealBinary(tool.Name, *binDir)
		if err != nil {
			log.Fatal(err)
		}
		real = found
	}
	if err := os.MkdirAll(*binDir, 0o755); err != nil {
		log.Fatal(err)
	}
	if _, err := cert.OpenAuthority(*caPath, *caKeyPath); err != nil {
		log.Fatal(err)
	}
	sessionToken := *sessionTokenFlag
	if sessionToken == "" {
		sessionToken = os.Getenv("LYREBIRD_PROXY_SESSION")
	}
	if sessionToken == "" {
		var err error
		sessionToken, err = client.EnsureSessionToken(*sessionPath)
		if err != nil {
			log.Fatal(err)
		}
	}
	authenticatedProxyURL, err := proxyURLWithSession(*proxyURL, sessionToken)
	if err != nil {
		log.Fatal(err)
	}
	path := filepath.Join(*binDir, tool.Name)
	if err := os.WriteFile(path, []byte(wrapperScript(tool, real, authenticatedProxyURL, *caPath)), 0o755); err != nil {
		log.Fatal(err)
	}
	fmt.Fprintf(os.Stderr, "installed %s wrapper at %s\n", tool.Name, path)
	fmt.Fprintf(os.Stderr, "put %s before the real tool directory in PATH\n", *binDir)
}

func execRoute(args []string) {
	fs := flag.NewFlagSet("exec", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: lyre exec <tool> -- <command> [args...]")
	}
	toolName, rest := splitToolArg(args)
	_ = fs.Parse(rest)
	if toolName == "" || fs.NArg() == 0 {
		fs.Usage()
		os.Exit(2)
	}
	argv := fs.Args()
	if len(argv) > 0 && argv[0] == "--" {
		argv = argv[1:]
	}
	if len(argv) == 0 {
		fs.Usage()
		os.Exit(2)
	}
	result, err := (&routeb.Runner{Audit: audit.NewLog()}).Run(context.Background(), definition.MustGet(toolName), argv...)
	_, _ = os.Stdout.Write(result.Stdout)
	_, _ = os.Stderr.Write(result.Stderr)
	if err != nil {
		if result.ExitCode != 0 {
			os.Exit(result.ExitCode)
		}
		log.Fatal(err)
	}
}

func serve(args []string) {
	var tokens repeatedFlag
	var awsKeys repeatedFlag
	var mappings repeatedFlag
	var selectedTools repeatedFlag

	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	listen := fs.String("listen", "127.0.0.1:8181", "HTTP proxy listen address")
	storePath := fs.String("store", client.ServerStorePath(), "server credential store path")
	caPath := fs.String("ca", client.CAPath(), "Lyrebird CA certificate path")
	caKeyPath := fs.String("ca-key", client.CAKeyPath(), "Lyrebird CA private key path")
	sessionPath := fs.String("session", client.SessionTokenPath(), "client proxy session token path")
	sessionTokenFlag := fs.String("session-token", "", "proxy session token required from wrappers")
	noAuth := fs.Bool("no-auth", false, "disable proxy session authentication")
	readOnly := fs.Bool("read-only", false, "deny mutating HTTP methods")
	fs.Var(&tokens, "token", "credential in name=value form; repeatable")
	fs.Var(&awsKeys, "aws", "AWS credential in name=access_key:secret_key[:session_token] form; repeatable")
	fs.Var(&mappings, "map", "test/dev upstream mapping in host=http://host:port form; repeatable")
	fs.Var(&selectedTools, "tool", "built-in tool to enable; repeatable; defaults to all proxy tools")
	_ = fs.Parse(args)

	secrets, err := store.OpenFile(*storePath)
	if err != nil {
		log.Fatal(err)
	}
	for _, item := range tokens {
		name, value, ok := strings.Cut(item, "=")
		if !ok || name == "" {
			log.Fatalf("invalid -token %q; want name=value", item)
		}
		if err := secrets.PutToken(name, value); err != nil {
			log.Fatal(err)
		}
	}
	for _, item := range awsKeys {
		name, value, ok := strings.Cut(item, "=")
		if !ok || name == "" {
			log.Fatalf("invalid -aws %q; want name=access_key:secret_key[:session_token]", item)
		}
		credential, err := parseAWSCredential(value)
		if err != nil {
			log.Fatal(err)
		}
		if err := secrets.PutAWS(name, credential); err != nil {
			log.Fatal(err)
		}
	}

	resolveMap := map[string]*url.URL{}
	for _, item := range mappings {
		host, rawURL, ok := strings.Cut(item, "=")
		if !ok || host == "" {
			log.Fatalf("invalid -map %q; want host=url", item)
		}
		parsed, err := url.Parse(rawURL)
		if err != nil {
			log.Fatalf("invalid -map %q: %v", item, err)
		}
		resolveMap[host] = parsed
	}

	tools := chooseTools(selectedTools)
	authority, err := cert.OpenAuthority(*caPath, *caKeyPath)
	if err != nil {
		log.Fatal(err)
	}
	sessionToken := ""
	if !*noAuth {
		sessionToken = *sessionTokenFlag
		if sessionToken == "" {
			sessionToken = os.Getenv("LYREBIRD_PROXY_SESSION")
		}
		if sessionToken == "" {
			sessionToken, err = client.EnsureSessionToken(*sessionPath)
			if err != nil {
				log.Fatal(err)
			}
		}
	}
	handler := &proxy.Handler{
		Tools:    tools,
		Store:    secrets,
		Audit:    audit.NewLog(),
		CA:       authority,
		Session:  sessionToken,
		ReadOnly: *readOnly,
		Resolve: func(host string) (*url.URL, bool) {
			target, ok := resolveMap[host]
			return target, ok
		},
	}
	log.Printf("lyrebird proxy listening on http://%s with %d tools", *listen, len(tools))
	log.Fatal(http.ListenAndServe(*listen, handler))
}

func chooseTools(names []string) []definition.Tool {
	builtins := definition.Builtins()
	if len(names) == 0 {
		var tools []definition.Tool
		for _, tool := range builtins {
			if tool.Route == definition.RouteProxy {
				tools = append(tools, tool)
			}
		}
		return tools
	}
	var tools []definition.Tool
	for _, name := range names {
		tool, ok := builtins[name]
		if !ok {
			log.Fatalf("unknown tool %q", name)
		}
		tools = append(tools, tool)
	}
	return tools
}

type repeatedFlag []string

func (r *repeatedFlag) String() string {
	return strings.Join(*r, ",")
}

func (r *repeatedFlag) Set(value string) error {
	*r = append(*r, value)
	return nil
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage: lyre <command> [args]

commands:
  definitions          print built-in tool definitions as JSON
  env <tool>           print placeholder env exports for a tool wrapper
  login <tool>          store a tool credential on the Lyrebird server
  install <tool>        install a wrapper for a real CLI binary
  exec <tool> -- ...    run an allowlisted Route B command
  serve [flags]        run the Route A HTTP proxy prototype`)
}

func singleTokenCredential(tool definition.Tool) (string, error) {
	seen := map[string]bool{}
	for _, binding := range tool.Bindings {
		if binding.Kind == definition.BindingHeader || binding.Kind == definition.BindingBasic {
			seen[binding.Credential] = true
		}
	}
	if len(seen) != 1 {
		return "", fmt.Errorf("%s needs explicit -credential name=value values", tool.Name)
	}
	for name := range seen {
		return name, nil
	}
	return "", fmt.Errorf("%s has no token credential", tool.Name)
}

func singleAWSCredential(tool definition.Tool) (string, error) {
	seen := map[string]bool{}
	for _, binding := range tool.Bindings {
		if binding.Kind == definition.BindingAWSSigV4 {
			seen[binding.Credential] = true
		}
	}
	if len(seen) != 1 {
		return "", fmt.Errorf("%s needs explicit AWS credential naming", tool.Name)
	}
	for name := range seen {
		return name, nil
	}
	return "", fmt.Errorf("%s has no AWS credential", tool.Name)
}

func parseAWSCredential(value string) (store.AWSCredential, error) {
	parts := strings.SplitN(value, ":", 3)
	if len(parts) < 2 {
		return store.AWSCredential{}, fmt.Errorf("AWS credential must be access_key:secret_key[:session_token]")
	}
	credential := store.AWSCredential{AccessKeyID: parts[0], SecretAccessKey: parts[1]}
	if len(parts) == 3 {
		credential.SessionToken = parts[2]
	}
	return credential, nil
}

func findRealBinary(name, binDir string) (string, error) {
	pathEnv := os.Getenv("PATH")
	var kept []string
	for _, part := range filepath.SplitList(pathEnv) {
		clean, err := filepath.Abs(part)
		if err != nil {
			clean = part
		}
		target, err := filepath.Abs(binDir)
		if err != nil {
			target = binDir
		}
		if clean != target {
			kept = append(kept, part)
		}
	}
	old := os.Getenv("PATH")
	_ = os.Setenv("PATH", strings.Join(kept, string(os.PathListSeparator)))
	defer func() { _ = os.Setenv("PATH", old) }()
	return exec.LookPath(name)
}

func wrapperScript(tool definition.Tool, real, proxyURL, caPath string) string {
	var b strings.Builder
	b.WriteString("#!/bin/sh\n")
	b.WriteString("set -eu\n")
	for key, value := range tool.Placeholder.Env {
		fmt.Fprintf(&b, "export %s=%s\n", key, shellQuote(value))
	}
	fmt.Fprintf(&b, "export HTTP_PROXY=%s\n", shellQuote(proxyURL))
	fmt.Fprintf(&b, "export HTTPS_PROXY=%s\n", shellQuote(proxyURL))
	fmt.Fprintf(&b, "export ALL_PROXY=%s\n", shellQuote(proxyURL))
	fmt.Fprintf(&b, "export SSL_CERT_FILE=%s\n", shellQuote(caPath))
	fmt.Fprintf(&b, "export GIT_SSL_CAINFO=%s\n", shellQuote(caPath))
	fmt.Fprintf(&b, "export CURL_CA_BUNDLE=%s\n", shellQuote(caPath))
	fmt.Fprintf(&b, "export REQUESTS_CA_BUNDLE=%s\n", shellQuote(caPath))
	fmt.Fprintf(&b, "export NODE_EXTRA_CA_CERTS=%s\n", shellQuote(caPath))
	fmt.Fprintf(&b, "export AWS_CA_BUNDLE=%s\n", shellQuote(caPath))
	b.WriteString("export NODE_USE_ENV_PROXY=1\n")
	fmt.Fprintf(&b, "exec %s \"$@\"\n", shellQuote(real))
	return b.String()
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}

func proxyURLWithSession(rawURL, token string) (string, error) {
	if token == "" {
		return rawURL, nil
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	parsed.User = url.UserPassword("lyre", token)
	return parsed.String(), nil
}

func readSecretFromStdin() (string, error) {
	body, err := io.ReadAll(os.Stdin)
	if err != nil {
		return "", err
	}
	value := strings.TrimRight(string(body), "\r\n")
	if value == "" {
		return "", fmt.Errorf("stdin secret is empty")
	}
	return value, nil
}

func splitToolArg(args []string) (string, []string) {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return "", args
	}
	return args[0], args[1:]
}
