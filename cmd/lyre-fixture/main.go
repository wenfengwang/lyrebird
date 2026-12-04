package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"

	"github.com/wenfengwang/lyrebird/internal/audit"
	"github.com/wenfengwang/lyrebird/internal/cert"
	"github.com/wenfengwang/lyrebird/internal/client"
	"github.com/wenfengwang/lyrebird/internal/definition"
	"github.com/wenfengwang/lyrebird/internal/fixture"
	"github.com/wenfengwang/lyrebird/internal/proxy"
	"github.com/wenfengwang/lyrebird/internal/store"
)

func main() {
	listen := flag.String("listen", "127.0.0.1:8181", "Lyrebird proxy listen address")
	token := flag.String("token", "ghp_real_fixture", "fixture GitHub token")
	flag.Parse()

	gh := fixture.NewGitHub(*token)
	defer gh.Close()

	secrets := store.NewMemory()
	secrets.PutToken("github_token", *token)
	secrets.PutToken("anthropic_api_key", gh.AnthropicKey)
	secrets.PutToken("datadog_api_key", gh.DatadogAPI)
	secrets.PutToken("datadog_app_key", gh.DatadogApp)
	secrets.PutToken("google_access_token", gh.GoogleAccess)
	secrets.PutToken("grpc_token", gh.GRPCToken)
	secrets.PutAWS("aws_default", store.AWSCredential{
		AccessKeyID:     gh.AWSAccessKey,
		SecretAccessKey: "aws-real-secret-fixture",
	})
	authority, err := cert.OpenAuthority(client.CAPath(), client.CAKeyPath())
	if err != nil {
		log.Fatal(err)
	}
	upstream, err := url.Parse(gh.URL())
	if err != nil {
		log.Fatal(err)
	}
	handler := &proxy.Handler{
		Tools: []definition.Tool{
			definition.MustGet("gh"),
			definition.MustGet("anthropic"),
			definition.MustGet("datadog"),
			definition.MustGet("aws"),
			definition.MustGet("gcloud"),
			definition.MustGet("grpcdemo"),
		},
		Store:     secrets,
		Audit:     audit.NewLog(),
		CA:        authority,
		Transport: gh.Transport(),
		Resolve: func(host string) (*url.URL, bool) {
			switch host {
			case "api.github.com", "github.com", "api.anthropic.com", "api.datadoghq.com", "s3.amazonaws.com", "storage.googleapis.com", "grpc.lyrebird.test":
				return upstream, true
			}
			return nil, false
		},
	}

	fmt.Printf("LYREBIRD_FIXTURE_URL=%s\n", gh.URL())
	fmt.Printf("LYREBIRD_PROXY=http://%s\n", *listen)
	fmt.Printf("LYREBIRD_CA=%s\n", client.CAPath())
	fmt.Printf("LYREBIRD_TOKEN=%s\n", *token)

	server := &http.Server{Addr: *listen, Handler: handler}
	go func() {
		log.Fatal(server.ListenAndServe())
	}()

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	<-ch
}
