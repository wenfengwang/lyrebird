package main

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

func main() {
	target := flag.String("target", "https://grpc.lyrebird.test/lyrebird.fixture.Echo/Ping", "gRPC endpoint URL")
	message := flag.String("message", "ping", "fixture message")
	flag.Parse()

	client, err := httpClient()
	if err != nil {
		log.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, *target, bytes.NewReader(grpcFrame(*message)))
	if err != nil {
		log.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/grpc")
	req.Header.Set("TE", "trailers")
	if token := os.Getenv("GRPC_AUTH_TOKEN"); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		log.Fatalf("status %d: %s", resp.StatusCode, body)
	}
	if got := resp.Trailer.Get("Grpc-Status"); got != "0" {
		log.Fatalf("grpc-status = %q, want 0", got)
	}
	fmt.Println(grpcPayload(body))
}

func httpClient() (*http.Client, error) {
	roots, err := x509.SystemCertPool()
	if err != nil {
		roots = x509.NewCertPool()
	}
	for _, name := range []string{"SSL_CERT_FILE", "CURL_CA_BUNDLE"} {
		path := os.Getenv(name)
		if path == "" {
			continue
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		roots.AppendCertsFromPEM(body)
	}
	return &http.Client{Transport: &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
			RootCAs:    roots,
			NextProtos: []string{"h2", "http/1.1"},
		},
		ForceAttemptHTTP2: true,
	}}, nil
}

func grpcFrame(message string) []byte {
	body := []byte(message)
	frame := make([]byte, 5+len(body))
	binary.BigEndian.PutUint32(frame[1:5], uint32(len(body)))
	copy(frame[5:], body)
	return frame
}

func grpcPayload(frame []byte) string {
	if len(frame) < 5 || frame[0] != 0 {
		return ""
	}
	size := binary.BigEndian.Uint32(frame[1:5])
	if uint32(len(frame)-5) < size {
		return ""
	}
	return strings.TrimSpace(string(frame[5 : 5+size]))
}
