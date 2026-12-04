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
- a Route B allowlisted remote-execution runner spike.

Build and test:

```sh
go test ./...
go build ./cmd/lyre
```

Inspect built-in definitions:

```sh
go run ./cmd/lyre definitions
go run ./cmd/lyre env gh
```

Store a GitHub token on the Lyrebird server side, install a wrapper, and run the proxy:

```sh
go run ./cmd/lyre login gh -token ghp_real_token
go run ./cmd/lyre install gh -real "$(command -v gh)"
export PATH="$HOME/.lyrebird/bin:$PATH"
go run ./cmd/lyre serve -tool gh
```

Inspect health and audit events:

```sh
curl http://127.0.0.1:8181/_lyrebird/health
curl http://127.0.0.1:8181/_lyrebird/audit
```

The current proxy is a development prototype used to validate the credential binding model. It can intercept HTTPS with a generated local CA, but production still needs remote deployment, client authentication, encrypted durable storage, rules, approval, stronger isolation, and deeper runtime trust-store hardening so real credentials never enter the tool-running machine.
