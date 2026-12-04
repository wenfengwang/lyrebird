package proxy

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/net/http2"

	"github.com/wenfengwang/lyrebird/internal/audit"
	"github.com/wenfengwang/lyrebird/internal/cert"
	"github.com/wenfengwang/lyrebird/internal/definition"
	"github.com/wenfengwang/lyrebird/internal/store"
)

type CredentialStore interface {
	Token(name string) (string, error)
	AWS(name string) (store.AWSCredential, error)
}

type TargetResolver func(host string) (*url.URL, bool)

type Handler struct {
	Tools     []definition.Tool
	Store     CredentialStore
	Audit     *audit.Log
	Transport http.RoundTripper
	Resolve   TargetResolver
	CA        *cert.Authority
	Session   string
	ReadOnly  bool
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/_lyrebird/") {
		h.serveManagement(w, r)
		return
	}
	if !h.authorized(r) {
		w.Header().Set("Proxy-Authenticate", "Bearer")
		http.Error(w, "lyrebird: proxy authentication required", http.StatusProxyAuthRequired)
		h.record(audit.Event{
			Route:    string(definition.RouteProxy),
			Method:   r.Method,
			Host:     hostFor(r),
			Path:     pathForAudit(r),
			Decision: "deny",
			Error:    "proxy authentication required",
		})
		return
	}
	if r.Method == http.MethodConnect {
		h.serveConnect(w, r)
		return
	}
	tool, bindings, host := h.match(r)
	if len(bindings) == 0 {
		http.Error(w, "lyrebird: no binding for host", http.StatusForbidden)
		h.record(audit.Event{
			Route:    string(definition.RouteProxy),
			Method:   r.Method,
			Host:     host,
			Path:     pathForAudit(r),
			Decision: "deny",
			Error:    "no binding for host",
		})
		return
	}
	if h.ReadOnly && !safeMethod(r.Method) {
		http.Error(w, "lyrebird: read-only policy denied request", http.StatusForbidden)
		h.record(audit.Event{
			Tool:     tool.Name,
			Route:    string(definition.RouteProxy),
			Method:   r.Method,
			Host:     host,
			Path:     pathForAudit(r),
			Decision: "deny",
			Error:    "read-only policy denied request",
		})
		return
	}
	if h.serveSyntheticBinding(w, r, tool, bindings, host) {
		return
	}

	out, err := cloneProxyRequest(r, host, h.Resolve)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		h.record(audit.Event{
			Tool:     tool.Name,
			Route:    string(definition.RouteProxy),
			Method:   r.Method,
			Host:     host,
			Path:     pathForAudit(r),
			Decision: "deny",
			Error:    err.Error(),
		})
		return
	}

	for _, binding := range bindings {
		if err := h.applyBinding(out, binding); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			h.record(audit.Event{
				Tool:     tool.Name,
				Route:    string(definition.RouteProxy),
				Method:   r.Method,
				Host:     host,
				Path:     pathForAudit(r),
				Decision: "deny",
				Error:    err.Error(),
			})
			return
		}
	}

	transport := h.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}
	resp, err := transport.RoundTrip(out)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		h.record(audit.Event{
			Tool:     tool.Name,
			Route:    string(definition.RouteProxy),
			Method:   r.Method,
			Host:     host,
			Path:     pathForAudit(r),
			Decision: "error",
			Error:    err.Error(),
		})
		return
	}
	if resp.StatusCode == http.StatusSwitchingProtocols {
		h.tunnelUpgrade(w, resp)
		h.record(audit.Event{
			Tool:       tool.Name,
			Route:      string(definition.RouteProxy),
			Method:     r.Method,
			Host:       host,
			Path:       pathForAudit(r),
			StatusCode: resp.StatusCode,
			Decision:   "allow",
		})
		return
	}
	defer resp.Body.Close()

	copyHeader(w.Header(), resp.Header)
	declareTrailers(w.Header(), resp.Trailer)
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
	copyTrailer(w.Header(), resp.Trailer)
	h.record(audit.Event{
		Tool:       tool.Name,
		Route:      string(definition.RouteProxy),
		Method:     r.Method,
		Host:       host,
		Path:       pathForAudit(r),
		StatusCode: resp.StatusCode,
		Decision:   "allow",
	})
}

func (h *Handler) tunnelUpgrade(w http.ResponseWriter, resp *http.Response) {
	defer resp.Body.Close()
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "lyrebird: response writer cannot hijack", http.StatusInternalServerError)
		return
	}
	upstream, ok := resp.Body.(io.ReadWriteCloser)
	if !ok {
		http.Error(w, "lyrebird: upstream upgrade body is not writable", http.StatusBadGateway)
		return
	}
	client, _, err := hijacker.Hijack()
	if err != nil {
		return
	}
	defer client.Close()
	if err := resp.Write(client); err != nil {
		return
	}
	done := make(chan struct{}, 2)
	go func() {
		_, _ = io.Copy(upstream, client)
		done <- struct{}{}
	}()
	go func() {
		_, _ = io.Copy(client, upstream)
		done <- struct{}{}
	}()
	<-done
}

func (h *Handler) serveManagement(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/_lyrebird/health":
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true}`+"\n")
	case "/_lyrebird/audit":
		w.Header().Set("Content-Type", "application/json")
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		if h.Audit == nil {
			_ = enc.Encode([]audit.Event{})
			return
		}
		_ = enc.Encode(h.Audit.Events())
	default:
		http.NotFound(w, r)
	}
}

func (h *Handler) authorized(r *http.Request) bool {
	if h.Session == "" {
		return true
	}
	header := r.Header.Get("Proxy-Authorization")
	if strings.HasPrefix(header, "Bearer ") && strings.TrimPrefix(header, "Bearer ") == h.Session {
		return true
	}
	username, password, ok := parseBasicProxyAuth(header)
	if ok && username == "lyre" && password == h.Session {
		return true
	}
	return false
}

func (h *Handler) serveSyntheticBinding(w http.ResponseWriter, r *http.Request, tool definition.Tool, bindings []definition.Binding, host string) bool {
	for _, binding := range bindings {
		if binding.Kind != definition.BindingOAuthToken {
			continue
		}
		if binding.TokenPath != "" && r.URL.Path != binding.TokenPath {
			continue
		}
		placeholder := binding.PlaceholderToken
		if placeholder == "" {
			placeholder = "lyrebird.placeholder.access_token"
		}
		_, _ = io.Copy(io.Discard, r.Body)
		_ = r.Body.Close()
		body, _ := json.Marshal(map[string]any{
			"access_token": placeholder,
			"expires_in":   3600,
			"token_type":   "Bearer",
		})
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(body)+1))
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(append(body, '\n'))
		h.record(audit.Event{
			Tool:       tool.Name,
			Route:      string(definition.RouteProxy),
			Method:     r.Method,
			Host:       host,
			Path:       pathForAudit(r),
			StatusCode: http.StatusOK,
			Decision:   "allow",
		})
		return true
	}
	return false
}

func (h *Handler) serveConnect(w http.ResponseWriter, r *http.Request) {
	if h.CA == nil {
		http.Error(w, "lyrebird: CONNECT requires a certificate authority", http.StatusNotImplemented)
		return
	}
	host := connectHost(r.Host)
	if _, bindings, _ := h.match(&http.Request{Host: host}); len(bindings) == 0 {
		http.Error(w, "lyrebird: no binding for CONNECT host", http.StatusForbidden)
		h.record(audit.Event{
			Route:    string(definition.RouteProxy),
			Method:   r.Method,
			Host:     host,
			Decision: "deny",
			Error:    "no binding for CONNECT host",
		})
		return
	}

	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "lyrebird: response writer cannot hijack", http.StatusInternalServerError)
		return
	}
	rawConn, _, err := hijacker.Hijack()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_, _ = io.WriteString(rawConn, "HTTP/1.1 200 Connection Established\r\n\r\n")
	go h.serveMITM(rawConn, host)
}

func (h *Handler) serveMITM(rawConn net.Conn, host string) {
	defer rawConn.Close()
	tlsConn := tls.Server(rawConn, &tls.Config{
		MinVersion: tls.VersionTLS12,
		NextProtos: []string{"h2", "http/1.1"},
		GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
			return h.CA.CertificateForHost(host)
		},
	})
	if err := tlsConn.Handshake(); err != nil {
		h.record(audit.Event{
			Route:    string(definition.RouteProxy),
			Host:     host,
			Decision: "error",
			Error:    err.Error(),
		})
		return
	}
	if tlsConn.ConnectionState().NegotiatedProtocol == "h2" {
		h.serveHTTP2MITM(tlsConn, host)
		return
	}
	reader := bufio.NewReader(tlsConn)
	for {
		req, err := http.ReadRequest(reader)
		if err != nil {
			return
		}
		req.URL.Scheme = "https"
		req.URL.Host = host
		req.Host = host
		req.RequestURI = req.URL.RequestURI()
		req.RemoteAddr = rawConn.RemoteAddr().String()
		state := tlsConn.ConnectionState()
		req.TLS = &state

		if err := h.serveHTTP1MITMRequest(tlsConn, req); err != nil {
			return
		}
	}
}

func (h *Handler) serveHTTP1MITMRequest(conn net.Conn, req *http.Request) error {
	resp, err := h.roundTripMITM(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if err := resp.Write(conn); err != nil {
		return err
	}
	if flusher, ok := conn.(interface{ Flush() error }); ok {
		_ = flusher.Flush()
	}
	if shouldClose(req, resp) {
		return io.EOF
	}
	return nil
}

func (h *Handler) serveHTTP2MITM(conn net.Conn, host string) {
	server := &http2.Server{}
	server.ServeConn(conn, &http2.ServeConnOpts{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			req.URL.Scheme = "https"
			req.URL.Host = host
			req.Host = host
			req.RemoteAddr = conn.RemoteAddr().String()
			h.ServeHTTP(w, req)
		}),
	})
}

func (h *Handler) roundTripMITM(req *http.Request) (*http.Response, error) {
	rec := newMITMRecorder()
	h.ServeHTTP(rec, req)
	return rec.Result(), nil
}

type mitmRecorder struct {
	header http.Header
	body   *bytes.Buffer
	code   int
}

func newMITMRecorder() *mitmRecorder {
	return &mitmRecorder{
		header: make(http.Header),
		body:   &bytes.Buffer{},
		code:   http.StatusOK,
	}
}

func (r *mitmRecorder) Header() http.Header {
	return r.header
}

func (r *mitmRecorder) WriteHeader(code int) {
	r.code = code
}

func (r *mitmRecorder) Write(body []byte) (int, error) {
	return r.body.Write(body)
}

func (r *mitmRecorder) Result() *http.Response {
	resp := &http.Response{
		StatusCode: r.code,
		Status:     fmt.Sprintf("%d %s", r.code, http.StatusText(r.code)),
		Proto:      "HTTP/1.1",
		ProtoMajor: 1,
		ProtoMinor: 1,
		Header:     r.header.Clone(),
		Body:       io.NopCloser(bytes.NewReader(r.body.Bytes())),
	}
	resp.ContentLength = int64(r.body.Len())
	return resp
}

func (h *Handler) applyBinding(r *http.Request, binding definition.Binding) error {
	switch binding.Kind {
	case definition.BindingHeader:
		secret, err := h.Store.Token(binding.Credential)
		if err != nil {
			return fmt.Errorf("header binding %s: %w", binding.Credential, err)
		}
		r.Header.Set(binding.HeaderName, renderSecret(binding.Template, secret))
	case definition.BindingBasic:
		secret, err := h.Store.Token(binding.Credential)
		if err != nil {
			return fmt.Errorf("basic binding %s: %w", binding.Credential, err)
		}
		username := renderSecret(binding.BasicUsername, secret)
		password := renderSecret(binding.BasicPassword, secret)
		r.SetBasicAuth(username, password)
	case definition.BindingAWSSigV4:
		secret, err := h.Store.AWS(binding.Credential)
		if err != nil {
			return fmt.Errorf("aws binding %s: %w", binding.Credential, err)
		}
		return SignAWSV4(r, secret, binding.AWSRegion, binding.AWSService)
	case definition.BindingOAuthToken:
		// OAuth token endpoint bindings are served before forwarding.
	default:
		return fmt.Errorf("unsupported binding kind %q", binding.Kind)
	}
	return nil
}

func (h *Handler) match(r *http.Request) (definition.Tool, []definition.Binding, string) {
	host := hostFor(r)
	for _, tool := range h.Tools {
		var bindings []definition.Binding
		for _, binding := range tool.Bindings {
			if hostMatches(binding.Host, host) {
				bindings = append(bindings, binding)
			}
		}
		if len(bindings) > 0 {
			return tool, bindings, host
		}
	}
	return definition.Tool{}, nil, host
}

func cloneProxyRequest(r *http.Request, logicalHost string, resolve TargetResolver) (*http.Request, error) {
	out := r.Clone(r.Context())
	out.RequestURI = ""
	out.Header = r.Header.Clone()

	if out.URL.Scheme == "" {
		if r.TLS != nil {
			out.URL.Scheme = "https"
		} else {
			out.URL.Scheme = "http"
		}
	}
	if out.URL.Host == "" {
		out.URL.Host = logicalHost
	}
	out.Host = logicalHost

	if resolve != nil {
		target, ok := resolve(logicalHost)
		if ok {
			out.URL.Scheme = target.Scheme
			out.URL.Host = target.Host
			out.URL.User = nil
		}
	}

	if out.URL.Scheme == "" || out.URL.Host == "" {
		return nil, errors.New("lyrebird: request is missing target host")
	}
	return out, nil
}

func hostFor(r *http.Request) string {
	host := ""
	if r.URL != nil {
		host = r.URL.Host
	}
	if host == "" {
		host = r.Host
	}
	if strings.Contains(host, "@") {
		if u, err := url.Parse("//" + host); err == nil {
			host = u.Host
		}
	}
	if h := r.Header.Get("Host"); h != "" && r.URL.Host == "" {
		host = h
	}
	if strings.Contains(host, ":") {
		if u, err := url.Parse("//" + host); err == nil {
			return u.Hostname()
		}
	}
	return host
}

func connectHost(value string) string {
	if strings.Contains(value, ":") {
		if u, err := url.Parse("//" + value); err == nil {
			return u.Hostname()
		}
	}
	return value
}

func shouldClose(req *http.Request, resp *http.Response) bool {
	return req.Close || resp.Close || strings.EqualFold(req.Header.Get("Connection"), "close")
}

func safeMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	default:
		return false
	}
}

func pathForAudit(r *http.Request) string {
	if r.URL == nil {
		return ""
	}
	if r.URL.RawQuery == "" {
		return r.URL.EscapedPath()
	}
	return r.URL.EscapedPath() + "?" + r.URL.RawQuery
}

func hostMatches(pattern, host string) bool {
	if pattern == host {
		return true
	}
	if strings.HasPrefix(pattern, "*.") {
		return strings.HasSuffix(host, strings.TrimPrefix(pattern, "*"))
	}
	return false
}

func renderSecret(template, secret string) string {
	if template == "" {
		return secret
	}
	return strings.ReplaceAll(template, "{{secret}}", secret)
}

func parseBasicProxyAuth(header string) (string, string, bool) {
	if !strings.HasPrefix(header, "Basic ") {
		return "", "", false
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(header, "Basic "))
	if err != nil {
		return "", "", false
	}
	username, password, ok := strings.Cut(string(decoded), ":")
	return username, password, ok
}

func copyHeader(dst, src http.Header) {
	for key, values := range src {
		for _, value := range values {
			dst.Add(key, value)
		}
	}
}

func declareTrailers(header http.Header, trailers http.Header) {
	for key := range trailers {
		header.Add("Trailer", key)
	}
}

func copyTrailer(dst, src http.Header) {
	for key, values := range src {
		dst.Del(key)
		for _, value := range values {
			dst.Add(key, value)
		}
	}
}

func (h *Handler) record(event audit.Event) {
	if h.Audit != nil {
		h.Audit.Record(event)
	}
}
