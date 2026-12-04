# Lyrebird

An open-source package manager and proxy for command-line tools, built so that credentials never live on the machine where the tools run.

`lyre install aws` installs a local `aws` that behaves exactly like the official one, while logins and credentials stay on the Lyrebird server.

See [docs/product.md](docs/product.md) for the product definition.

## Prototype

This repository now includes the first Go prototype of the Lyrebird core:

- declarative tool definitions for different credential paths;
- a Route A HTTP/HTTPS proxy that injects server-held credentials;
- dynamic local CA generation for HTTPS `CONNECT` interception;
- `lyre login` server-side credential storage;
- `lyre install` wrapper generation with placeholder credentials;
- audit events for proxied requests;
- an AWS SigV4 re-signing spike;
- OAuth token endpoint mint/refresh placeholder handling;
- HTTP Upgrade/WebSocket-style long connection tunneling;
- HTTP/2 gRPC metadata injection through HTTPS `CONNECT` MITM;
- a Route B allowlisted remote-execution runner spike with a temporary workdir and reduced environment;
- a minimal Postgres wire-protocol fixture for database-client validation;
- a container image shape for running the proxy away from the tool host.

Build and test:

```sh
make test
make build
make docker-build
```

Inspect built-in definitions:

```sh
go run ./cmd/lyre definitions
go run ./cmd/lyre env gh
```

Store a GitHub token on the Lyrebird server side, install a wrapper, and run the proxy:

```sh
printf '%s\n' ghp_real_token | go run ./cmd/lyre login gh -token-stdin
go run ./cmd/lyre install gh -real "$(command -v gh)"
export PATH="$HOME/.lyrebird/bin:$PATH"
go run ./cmd/lyre serve -tool gh
```

For a remote proxy, run `serve` on the server with an explicit session token and install local wrappers with the same token:

```sh
export LYREBIRD_PROXY_SESSION="$(openssl rand -hex 32)"
docker run -p 8181:8181 -e LYREBIRD_PROXY_SESSION lyrebird:prototype
go run ./cmd/lyre install gh -real "$(command -v gh)" -proxy http://server.example:8181 -session-token "$LYREBIRD_PROXY_SESSION"
```

Use `-read-only` on `serve` to deny mutating HTTP methods before they reach the upstream service:

```sh
go run ./cmd/lyre serve -tool gh -read-only
```

Inspect health and audit events:

```sh
curl http://127.0.0.1:8181/_lyrebird/health
curl http://127.0.0.1:8181/_lyrebird/audit
```

Run the end-to-end fixture demo with the real `gh` and `git` binaries:

```sh
make demo-gh
```

The demo starts a local fake GitHub upstream, runs the Lyrebird proxy, installs a `gh` wrapper, proves `gh api user` works through HTTPS `CONNECT`, and proves git-over-HTTPS gets only a placeholder from `gh auth git-credential` while the proxy injects the server-held token upstream.

Run the broader path demo:

```sh
make demo-paths
```

That demo drives custom headers, multiple headers, AWS SigV4 re-signing with the real `aws` CLI, and Route B execution against fixtures.

It also covers OAuth token minting for a gcloud-shaped flow, HTTP Upgrade long connections, HTTP/2 gRPC metadata injection, and a real `psql` client speaking the Postgres wire protocol to a fixture server.

Run the remote deployment smoke demo when Docker is available:

```sh
make demo-remote-container
```

That demo builds the server image, starts `lyre serve` in a container, and verifies the remote proxy requires the configured session token.

The current proxy is a development prototype used to validate the credential binding model. It can run remotely in a container and intercept HTTPS with a generated CA, but production still needs real client identity, encrypted durable storage, rules, approval, stronger process/network isolation, and deeper runtime trust-store hardening so real credentials never enter the tool-running machine.
