# Lyrebird prototype architecture

This prototype turns the product definition into code for the credential paths that should drive the first production abstraction.

## What is implemented

The Go module has five core packages:

- `internal/definition`: declarative tool definitions.
- `internal/store`: server-side credential storage interface and in-memory implementation.
- `internal/proxy`: Route A request proxy and credential injection.
- `internal/audit`: append-only in-memory audit log.
- `internal/routeb`: Route B allowlisted remote command runner spike.

The `lyre` binary currently exposes:

- `lyre definitions`: print the built-in tool definitions.
- `lyre env <tool>`: print the placeholder environment a wrapper would inject.
- `lyre login <tool>`: store a credential in the server-side store.
- `lyre install <tool>`: generate a wrapper that injects placeholder credentials and proxy/CA settings.
- `lyre serve`: run the proxy with server-held credentials.
- `lyre exec <tool> -- ...`: run an allowlisted Route B command with a reduced environment.

## Credential paths covered

The end-to-end tests cover one representative for each early path:

| Path | Tool definition | Binding behavior |
|---|---|---|
| Header replacement | `gh` | Replaces `Authorization` with `token {{secret}}` |
| Basic construction | `gh` git host | Builds `Basic base64(x-access-token:{{secret}})` |
| Custom header | `anthropic` | Replaces `x-api-key` |
| Multiple headers | `datadog` | Injects both `DD-API-KEY` and `DD-APPLICATION-KEY` |
| Request signing | `aws` | Re-signs a request with AWS SigV4 |
| OAuth mint/refresh | `gcloud` | Returns a placeholder access token from the OAuth token endpoint, then injects the real server-held access token into Google API calls |
| Long connection | `datadog` fixture | Tunnels HTTP `101 Switching Protocols` connections after injecting headers |
| HTTP/2 gRPC | `grpcdemo` | MITMs HTTPS `CONNECT`, negotiates `h2`, replaces placeholder gRPC metadata, and forwards to an HTTP/2 upstream |
| Remote execution | `psql` | Runs an allowlisted server-side command in a temporary workdir with a reduced environment and audits it |
| Database protocol | `psql` fixture | Exercises the real Postgres wire protocol with the stock `psql` client |

These are deliberately broader than one CLI. The goal of this stage is to learn the definition schema and proxy/exec contracts before adding many tools.

The long-connection path covers both HTTP Upgrade/WebSocket-style behavior and HTTP/2 gRPC. The gRPC fixture uses real HTTP/2 framing and gRPC message/trailer framing, but intentionally avoids generated protobuf stubs so the demo has no external CLI dependency.

## HTTPS interception

`lyre install` and `lyre serve` create a local development CA under `~/.lyrebird/server/` by default. The wrapper exports common trust-store variables:

- `SSL_CERT_FILE`
- `GIT_SSL_CAINFO`
- `CURL_CA_BUNDLE`
- `REQUESTS_CA_BUNDLE`
- `NODE_EXTRA_CA_CERTS`

The proxy handles HTTPS `CONNECT` by dynamically signing a leaf certificate for the requested host, reading the HTTP request inside the TLS stream, applying the same credential bindings, and forwarding the request upstream.

This proves the mechanism, but production should move the proxy off the tool-running machine and replace this local development CA workflow with a deployment-specific trust model.

## Server-side state

The prototype stores credentials in `~/.lyrebird/server/credentials.json` unless `LYREBIRD_HOME` or `-store` overrides it. The file is mode `0600`. This is intentionally a prototype store: production needs encryption at rest, server authentication, revocation state, and multi-user separation.

The proxy exposes local development endpoints:

- `/_lyrebird/health`
- `/_lyrebird/audit`

## Read-only policy

`lyre serve -read-only` denies mutating HTTP methods before credential injection and records the denial in the audit log. This is the first small version of request rules from the product definition. It is intentionally global in the prototype; production rules should be per tool, credential, actor, host, path, method, and approval state.

## Proxy session

The wrapper proxy URL includes a generated session credential as userinfo:

```text
http://lyre:<session>@127.0.0.1:8181
```

Most HTTP clients turn that into `Proxy-Authorization: Basic ...`. The proxy also accepts `Proxy-Authorization: Bearer <session>`. This is not a replacement for production client authentication, but it prevents an unauthenticated local process from using a running development proxy by accident.

For remote deployment the session token can be supplied explicitly on both sides:

```sh
export LYREBIRD_PROXY_SESSION="$(openssl rand -hex 32)"
lyre serve -listen 0.0.0.0:8181
lyre install gh -proxy http://server.example:8181 -session-token "$LYREBIRD_PROXY_SESSION"
```

This lets the credential store, CA private key, and proxy session live on the server while wrappers run on another machine.

## Remote container shape

The repository includes a `Dockerfile` for the server side:

```sh
docker build -t lyrebird:prototype .
docker run -p 8181:8181 -e LYREBIRD_PROXY_SESSION lyrebird:prototype
```

The container runs as a non-root `lyrebird` user, stores server state under `/var/lib/lyrebird`, and exposes only the proxy process. The `make demo-remote-container` target builds this image and verifies that unauthenticated proxy use is denied.

This is still an early deployment shape, not a production isolation boundary. Production should put this behind TLS, use stable server identity, use an encrypted credential backend, and add network egress policy per tool.

## Route B isolation

Route B remains an allowlisted execution path, but the runner now defaults to:

- a fresh temporary working directory per invocation;
- a scoped `HOME` inside that temporary directory;
- `TMPDIR` set to the same isolated directory;
- no inherited environment except a minimal `PATH`, unless explicitly configured otherwise.

That is enough to validate the boundary for CLI flows that cannot be expressed as HTTP proxying. It is not yet a replacement for a real remote sandbox, PTY/file relay, or per-command filesystem/network policy.

## What is not implemented yet

The prototype does not yet claim production security:

- Full runtime trust-store setup for Go, Node, Python, git, curl, Java, and Rust across platforms.
- Durable encrypted credential storage.
- Production authentication from client wrappers to the Lyrebird server.
- Rules and human approval.
- Package installation and wrapper generation.
- grpc-go/grpcurl compatibility fixtures for bidi streaming, deadlines, cancellation, and large messages.
- File relay, PTY relay, and stronger sandbox isolation for Route B.

## Next production step

The next production milestone should turn the remote container shape into a real hosted server:

1. Server identity and TLS termination for the remote proxy.
2. Per-client authentication instead of one shared prototype session string.
3. Encrypted credential storage and revocation state.
4. Per-tool egress policy and read/write rules.
5. A remote `gh` wrapper flow where `gh api user` and git-over-HTTPS pass through the hosted proxy and the local machine never sees the real GitHub token.
