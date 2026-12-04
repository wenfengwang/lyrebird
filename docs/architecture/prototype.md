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

## Credential paths covered

The end-to-end tests cover one representative for each early path:

| Path | Tool definition | Binding behavior |
|---|---|---|
| Header replacement | `gh` | Replaces `Authorization` with `token {{secret}}` |
| Basic construction | `gh` git host | Builds `Basic base64(x-access-token:{{secret}})` |
| Custom header | `anthropic` | Replaces `x-api-key` |
| Multiple headers | `datadog` | Injects both `DD-API-KEY` and `DD-APPLICATION-KEY` |
| Request signing | `aws` | Re-signs a request with AWS SigV4 |
| Remote execution | `psql` | Runs an allowlisted server-side command and audits it |

These are deliberately broader than one CLI. The goal of this stage is to learn the definition schema and proxy/exec contracts before adding many tools.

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

## What is not implemented yet

The prototype does not yet claim production security:

- Full runtime trust-store setup for Go, Node, Python, git, curl, Java, and Rust across platforms.
- Remote deployment of the proxy away from the tool-running machine.
- Durable encrypted credential storage.
- Production authentication from client wrappers to the Lyrebird server.
- Rules and human approval.
- Package installation and wrapper generation.
- File relay, PTY relay, and sandbox isolation for Route B.

## Next production step

The next step should be a real `gh` wrapper flow:

1. `lyre login gh` stores a GitHub token on the server.
2. `lyre install gh` creates a wrapper that injects only placeholder values.
3. `gh api user` and git-over-HTTPS pass through the remote proxy.
4. The server audit log records host, method, path, status, and tool.
5. The local machine never sees the real GitHub token.
