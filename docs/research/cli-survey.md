# Lyrebird: which command-line tools to support

This survey answers open question 1 in `docs/product.md` ("the first set of supported tools"). It looks at where demand comes from, lists about 55 credentialed CLIs with how each one authenticates, recommends a first set for each route, and collects the details that affect Lyrebird's design.

Terms, as in `docs/product.md`:

- **Route A**: the official binary runs locally with a placeholder credential. Its HTTPS goes through the remote Lyrebird proxy, which swaps the placeholder for the real credential.
- **Route B**: the command runs on the server. The local binary is a shell that streams arguments, input, output and the exit code.
- **A+sign**: Route A, but the proxy must compute the credential value from the request (re-sign SigV4, compute HTTP Digest, build Basic) rather than replace a fixed string.
- **A+mint**: Route A for OAuth tools. The server holds the refresh token, mints short-lived access tokens, and puts them in requests. The local tool gets a placeholder that never expires, or the proxy answers the provider's token-refresh endpoint with placeholders.

Numbers were collected on 2026-12-04. Anything not checked against a primary source is marked [UNVERIFIED].

---

## 1. Sources of demand

### 1.1 1Password Shell Plugins (the closest existing product)

[github.com/1Password/shell-plugins](https://github.com/1Password/shell-plugins), 748 stars. The `plugins/` directory has **95 plugins**:

akamai, anthropic, argocd, atlas (MongoDB Atlas), aws, axiom, binance, cachix, cargo, circleci, civo, cline, cockroachdb, confluent, copilot, cratedb, crowdin, cursor, databricks, datadog, descope, digitalocean (doctl), doppler, exercism, expo, fastly, flyctl, fossa, gemini, gitea, github (gh), gitlab (glab), grok, gt (Graphite), hcloud, heroku, homebrew, huggingface, ibmcloud, influxdb, junie, kaggle, kiro, lacework, laravelforge, laravelvapor, linode, localstack, localxpose, motherduck, mysql, netlify, ngrok, notion, npm, octopus, ohdear, okta, openai, openbao, opencode, pipedream, postgresql (psql), postman, pulumi, pypi, railway, readme, redis, rediscloud, scaleway, sentry, snowflake, snyk, sonarqube, sourcegraph, spacelift, stackhero, stripe, terraform, todoist, tofu, treasuredata, tugboat, twilio, upcloud, upstash, vault, vercel, vertica, vultr, wrangler, yugabytedb, zapier, zendesk.

What this tells us:

- The list is driven by contributions, so it shows what developers asked for. It leans on cloud, deploy and database tools.
- 1Password injects into the local process (an environment variable or a temporary config file). Every one of these plugins therefore has a known environment variable or config file that accepts the credential. Lyrebird can reuse that knowledge to find where its placeholder goes.
- Recent additions are agent tools (cline, cursor, junie, kiro, opencode, copilot, gemini, grok). That shows the same users are now running agents.

### 1.2 heliohq/anycli (Helio's bashd engine)

[github.com/heliohq/anycli](https://github.com/heliohq/anycli), 5 stars, created 2026-03, last push 2026-08. It is a Go library and is described as "an embeddable Go core for running authenticated CLI/API tools with injected credentials". `definitions/tools/` has **148 JSON definitions**.

- **Only 4 wrap an official binary**: `github` (gh, with a minted GitHub App installation token), `supabase` (official CLI, pinned version, `SUPABASE_ACCESS_TOKEN`), `mongodb` (mongosh, connection string), `lark` (lark-cli).
- The other 144 are `"type": "service"` wrappers that Helio wrote over SaaS APIs. Examples: stripe (`STRIPE_ACCESS_TOKEN`), slack (`SLACK_BOT_TOKEN`), notion (`NOTION_TOKEN`), hubspot, salesforce, shopify, gmail, quickbooks, xero.
- By category: Finance 27, Productivity 21, Marketing 21, Sales 19, Social & Ads 18, Forms & Signing 14, Analytics 14, Support 10, Developer 4.

What this tells us: Helio's demand is business SaaS for non-developer agents, and most of those services have no official CLI. Lyrebird's promise is "the official CLI, unchanged", so it serves a different and smaller set: the developer tools in 1.1. The SaaS long tail would need either community CLIs or a generic `curl`/HTTP binding (see 4.12).

### 1.3 datawhalechina/anycli

[github.com/datawhalechina/anycli](https://github.com/datawhalechina/anycli), 2 stars. It is a Next.js site plus an npm client (`@lightcity/anycli`). The catalog lives in a database. The seed script `scripts/catalog.ts` lists only **13 tools**: lark-cli, wecom-cli, gh, ripgrep, fzf, uv, bun, aider, ollama, ruff, jq, git, ffmpeg. The public site (`anycli.linklearner.com`) had an expired TLS certificate on 2026-12-04, so the live catalog could not be listed. It is a weak signal. Of note: Chinese workplace CLIs (lark-cli, wecom-cli) sit next to gh.

### 1.4 Tools agents actually call

- **Bash dominates agent tool use.** TraceLab (University of Washington, 2026-07) parsed 158,610 Claude Code Bash calls and 264,670 Codex Bash calls. Git was about 3.6% of Claude's invocations and 5.9% of Codex's. The breakdown does not report credentialed CLIs such as gh or aws. [Source](https://syfi.cs.washington.edu/blog/2026-07-24-tracelab-bash/). No public breakdown by vendor exists. [UNVERIFIED] whether Anthropic or OpenAI publish one.
- **The case for CLI over MCP.** 2026 write-ups widely cite a Scalekit benchmark: MCP costs 4–32x more tokens than CLI. A GitHub MCP server alone loads about 55k tokens of schema ([Firecrawl](https://www.firecrawl.dev/blog/mcp-vs-cli), [Unblocked](https://getunblocked.com/blog/when-to-use-mcp-vs-cli/)). The same sources name credential isolation and audit as MCP's advantage. Lyrebird gives CLIs exactly that, which is its pitch.
- **Vendors now ship CLIs "for agents".** In 2025–2026:
  - OpenAI, `openai/openai-cli`, Go, 1.2k stars, created 2026-05.
  - Anthropic, `anthropics/anthropic-cli` (`ant`), Go, 757 stars, created 2026-01.
  - Datadog, `DataDog/pup`, Rust, 1.1k stars, "give your AI agent a Pup".
  - Google Workspace, `googleworkspace/cli` (`gws`), Rust, 32.6k stars in 9 months.
  - Notion, `ntn`, beta, launched 2026-05-13 ([Notion docs](https://developers.notion.com/cli/get-started/overview)).
  - Lark/Feishu `lark-cli`, CockroachDB `ccloud` ("agent-ready") [UNVERIFIED beyond blog coverage], Vercel's device-flow login.

  Each new CLI is another tool whose token an agent would otherwise hold.
- **Agent skill installs.** On [skills.sh](https://skills.sh/), the top credentialed skill families are:
  - Azure (`microsoft/azure-skills`, 7 skills of 578k–822k installs each)
  - Lark (8 skills, about 740k–967k each)
  - Supabase (382k–508k)
  - Prisma Postgres (about 460k)

  Skill install counts are inflated by bundles, so they show direction, not size.

### 1.5 Popularity signals

The table below has GitHub stars, npm downloads for the last month, Homebrew installs over 365 days, and PyPI downloads for the last month. SDK packages (`openai`, `anthropic`, `huggingface_hub`) count library use, not CLI use, so they are shown in parentheses.

| Tool | Stars | npm / month | brew / 365d | PyPI / month |
|---|---|---|---|---|
| gh | 47.5k | – | 3.27M | – |
| aws | 17.4k | – | 2.33M | 86.0M (awscli) |
| gcloud | – | – | 605k (cask) | – |
| kubectl | 3.4k | – | 549k | – |
| helm | 30.6k | – | 499k | – |
| psql (libpq) | – | – | 516k | – |
| glab | (gitlab.com) | – | 421k | – |
| 1Password op | – | – | 413k (cask) | – |
| redis-cli | – | – | 340k | – |
| mysql / client | – | – | 223k / 111k | – |
| flyctl | 1.7k | – | 194k | – |
| mongosh | 0.4k | – | 127k | – |
| hf | 4.1k | – | 103k | (308M SDK) |
| opentofu / terraform | 50.5k (tf) | – | 100k / 34k | – |
| railway | 0.6k | 1.73M | 70k | – |
| supabase | 2.5k | 37.9M | 59k | – |
| firebase-tools | 4.5k | 21.8M | 59k | – |
| doctl | 3.5k | – | 50k | – |
| wrangler | 4.8k (workers-sdk) | 203.9M | 41k | – |
| pulumi | 26.0k | – | 40k | – |
| stripe | 2.2k | – | 27k | – |
| hcloud | 1.9k | – | 22k | – |
| neonctl | 0.1k | 2.28M | 19k | – |
| snowflake (snow) | 0.3k | – | 19k | 1.0M |
| render | 0.1k | – | 13k | – |
| heroku | 0.9k | 51k | 14k | – |
| pup (Datadog) | 1.1k | – | 10k | – |
| jira-cli (community) | – | – | 9.8k | – |
| netlify | 1.9k | 2.20M | 9.6k | – |
| doppler | 0.4k | – | 7.5k | – |
| pscale | 0.7k | – | 3.0k | – |
| turso | 0.3k | – | 1.8k | – |
| vercel | 16.7k | 23.9M | – | – |
| sentry-cli | 1.0k | 168.1M | – | – |
| datadog-ci | 0.2k | 33.1M | – | – |
| eas-cli (Expo) | 1.4k | 10.0M | – | – |
| shopify | 0.8k | 4.09M | – | – |
| az | 4.7k | – | – | 2.5M |
| databricks | 0.4k | – | – | 6.7M (legacy py) |
| modal | – | – | – | 46.8M |
| twine | – | – | – | 14.9M |
| twilio | 0.2k | 68k | – | – |
| linear-cli (community) | 1.1k | – | – | – |
| openai-cli / ant | 1.2k / 0.8k | – | – | (398M / 217M SDK) |

Very high npm counts (wrangler, sentry-cli, datadog-ci, supabase) are mostly CI pipelines and project devDependencies, not people typing commands. Homebrew counts are the best proxy for interactive developer use. Terraform's low Homebrew count is because of the license change: HashiCorp ships it from its own tap.

---

## 2. Candidate table

Column key:

- **Off.**: official CLI (Y), or community (C).
- **Lang**: the runtime, which decides how to make it trust Lyrebird's CA:
  - Go on Linux: `SSL_CERT_FILE`.
  - Node: `NODE_EXTRA_CA_CERTS`.
  - Python requests: `REQUESTS_CA_BUNDLE`.
  - httpx: `SSL_CERT_FILE`.
  - Rust: depends on the TLS feature (see 4.2).
- **Auth on the wire**: what the credential looks like in requests.
- **Local store / env**: where the official tool keeps its credential, and the environment variable that overrides it.
- **Login**: how a user obtains the credential.

### 2.1 Code hosting

| Tool | Off. | Lang | Auth on the wire | Local store / env | Hosts | Login | Route | Notes |
|---|---|---|---|---|---|---|---|---|
| gh | Y | Go | `Authorization: token X` (REST and GraphQL). Git over HTTPS through the `gh auth git-credential` helper sends Basic `x-access-token:X` | OS keyring, or `~/.config/gh/hosts.yml`. `GH_TOKEN` / `GITHUB_TOKEN`, `GH_ENTERPRISE_TOKEN` | api.github.com, uploads.github.com, github.com (git). Release assets redirect to signed `objects.githubusercontent.com` URLs that need no auth | OAuth device flow; the token does not expire. PAT paste | **A** | The best first tool. Also needs Basic built for git. GHES means hosts chosen by the user. `gh codespace ssh` uses tunnels and is out of scope |
| glab | Y | Go | `PRIVATE-TOKEN: X` (PAT) or `Authorization: Bearer` (OAuth) | `~/.config/glab-cli/config.yml`. `GITLAB_TOKEN`, `GITLAB_HOST` | gitlab.com or a self-hosted host | PAT paste, or OAuth web flow with refresh | **A** (use a PAT; OAuth needs A+mint) | Self-hosted hosts are common |
| git (HTTPS) | Y | C | Basic built from the token | credential helpers | any | – | **A** | Comes with gh and glab. The server builds the Basic value. Git over SSH needs Route B or is out of scope |

### 2.2 Cloud

| Tool | Off. | Lang | Auth on the wire | Local store / env | Hosts | Login | Route | Notes |
|---|---|---|---|---|---|---|---|---|
| aws | Y | Python (bundled with v2) | **SigV4**: HMAC over method, path, query, some headers and the payload hash, with a date- and region-scoped key | `~/.aws/credentials`, SSO cache `~/.aws/sso/cache`. `AWS_ACCESS_KEY_ID`/`SECRET`/`SESSION_TOKEN`, `AWS_PROFILE`, `AWS_CA_BUNDLE` | Hundreds of `*.amazonaws.com` endpoints per service and region | keys paste; IAM Identity Center (SSO, device flow) | **B**, or **A+sign** | Re-signing works for header-signed requests (Fly's Tokenizer does this). It breaks for client-side presigning: `aws s3 presign`, `aws eks get-token` (a presigned STS URL), RDS IAM auth tokens. For S3 uploads see 4.7. A middle path is `credential_process` returning short-lived STS credentials, but that puts a real (if short-lived) credential locally and breaks requirement 2 |
| gcloud | Y | Python (bundled) | `Authorization: Bearer ya29…` (about 1 h), refreshed with a refresh token or by signing a JWT with a service-account key | `~/.config/gcloud/credentials.db`, `access_tokens.db`. `CLOUDSDK_AUTH_ACCESS_TOKEN_FILE`, `GOOGLE_APPLICATION_CREDENTIALS`, `CLOUDSDK_CORE_CUSTOM_CA_CERTS_FILE` | many `*.googleapis.com` hosts, oauth2.googleapis.com | browser OAuth; `--no-browser` remote flow; service-account key | **A+mint** looks feasible, otherwise **B** | `--access-token-file` / `CLOUDSDK_AUTH_ACCESS_TOKEN_FILE` makes gcloud use a static token without refreshing. Give it a placeholder, and the proxy puts a server-minted `ya29` token on `*.googleapis.com` [UNVERIFIED that every gcloud command works this way; some, such as `gcloud auth print-identity-token`, need the real credential]. `gsutil` is separate. Some APIs use gRPC [UNVERIFIED which] |
| az | Y | Python | Bearer (Entra ID / MSAL access tokens, per resource audience) | `~/.azure/msal_token_cache.json`. `REQUESTS_CA_BUNDLE` | management.azure.com, graph.microsoft.com, login.microsoftonline.com, per-service data planes | browser OAuth / device code; service principal (secret or certificate) | **B**, or **A+mint** with token-endpoint emulation | Several audiences mean several tokens. MSAL refreshes against login.microsoftonline.com, so the proxy would have to answer that endpoint with placeholders (see 4.6) |
| doctl | Y | Go | Bearer | `~/.config/doctl/config.yaml`. `DIGITALOCEAN_ACCESS_TOKEN` | api.digitalocean.com | token paste | **A** | `kubernetes cluster kubeconfig save` writes an exec credential that calls doctl, so it chains through Lyrebird |
| flyctl | Y | Go | `Authorization: FlyV1 <macaroon>` or Bearer | `~/.fly/config.yml`. `FLY_API_TOKEN` | api.fly.io (GraphQL), api.machines.dev | browser | **A** for the API; **B** for `ssh`, `proxy`, `console`, `wireguard`, and possibly `deploy` | `fly ssh`/`proxy`/`console` use a userspace WireGuard tunnel (not HTTP). `fly deploy` uses a remote builder that it reaches over WireGuard by default [UNVERIFIED in current versions; a Depot builder option exists]. Macaroons can be attenuated on the server, which suits scoping |
| hcloud | Y | Go | Bearer | `~/.config/hcloud/cli.toml`. `HCLOUD_TOKEN` | api.hetzner.cloud | token paste | **A** | Simple |
| linode / vultr / civo / scaleway / upcloud | Y | Go | Bearer, or a secret-key header (scaleway `X-Auth-Token`) | env var each | one API host each | paste | **A** | 1Password covers all of them. Low priority |
| ibmcloud | Y | Go | IAM bearer obtained by exchanging an API key | `~/.bluemix` | iam.cloud.ibm.com plus regional hosts | paste, SSO | **A+mint** | [UNVERIFIED] |

### 2.3 Deploy and PaaS

| Tool | Off. | Lang | Auth on the wire | Local store / env | Hosts | Login | Route | Notes |
|---|---|---|---|---|---|---|---|---|
| vercel | Y | Node | Bearer | `~/.local/share/com.vercel.cli/auth.json` [UNVERIFIED path]. `VERCEL_TOKEN` / `--token` | api.vercel.com; uploads; telemetry | **OAuth device flow** since 2025-09; email login removed 2026-02 ([changelog](https://vercel.com/changelog/new-vercel-cli-login-flow)) | **A** (an account token); A+mint if OAuth tokens expire [UNVERIFIED expiry] | `vercel env pull` writes the project's env secrets to local disk (4.9). Node's proxy handling applies (4.1) |
| netlify | Y | Node | Bearer | `~/.config/netlify/config.json`. `NETLIFY_AUTH_TOKEN` | api.netlify.com | browser OAuth (ticket polling) | **A** | `netlify env:list` reveals secrets |
| railway | Y | Rust (reqwest + rustls with native roots) | Bearer (account / team token); `Project-Access-Token: X` (project token) | `~/.railway/config.json`. `RAILWAY_API_TOKEN`, `RAILWAY_TOKEN` | backboard.railway.com/graphql/v2 | browser or pairing code | **A** | Uses websockets (`reqwest-websocket`, `async-tungstenite`) for logs and `railway ssh`. Native roots honor `SSL_CERT_FILE` |
| render | Y | Go | Bearer | `~/.render/cli.yaml` [UNVERIFIED]. `RENDER_API_KEY` | api.render.com | browser or API key | **A** | Simple |
| heroku | Y | Node (oclif) | Bearer | **`~/.netrc`** (api.heroku.com and git.heroku.com). `HEROKU_API_KEY` | api.heroku.com, git.heroku.com | browser OAuth | **A** | Git pushes use Basic. Declining tool |
| wrangler (Cloudflare) | Y | Node | Bearer API token, or OAuth access token (refreshes) | `~/.wrangler/config/default.toml` (Linux) [UNVERIFIED macOS path]. `CLOUDFLARE_API_TOKEN`, `CLOUDFLARE_ACCOUNT_ID` | api.cloudflare.com, dash.cloudflare.com (OAuth); `*.workers.dev` for previews | browser OAuth (PKCE) or API token paste | **A** with an API token. OAuth needs A+mint | `wrangler tail` and remote `dev` use websockets. `wrangler dev` runs workerd locally |
| firebase | Y | Node | Google Bearer from a refresh token | `~/.config/configstore/firebase-tools.json`. `GOOGLE_APPLICATION_CREDENTIALS`; `FIREBASE_TOKEN` is deprecated | many `*.googleapis.com`, firebase hosts | browser OAuth | **A+mint** or **B** | Same shape as gcloud |
| eas (Expo) | Y | Node | Bearer / `expo-session` header [UNVERIFIED] | `~/.expo/state.json`. `EXPO_TOKEN` | api.expo.dev | password, SSO, or token | **A** | 10M npm downloads a month |

### 2.4 Databases and BaaS

| Tool | Off. | Lang | Auth on the wire | Local store / env | Hosts | Login | Route | Notes |
|---|---|---|---|---|---|---|---|---|
| supabase | Y | Go historically; the repo is now mostly TypeScript (`apps/cli`) [UNVERIFIED which release ships it] | Bearer `sbp_…` to the Management API; **Postgres wire protocol with the DB password** for `db push/pull/dump`, `migration` | OS keyring or `~/.supabase/access-token`. `SUPABASE_ACCESS_TOKEN`, `SUPABASE_DB_PASSWORD` | api.supabase.com; `db.<ref>.supabase.co:5432` / pooler | browser (ECDH ticket) or token | **A** for Management API commands; DB commands need B or a Postgres proxy | **The placeholder must match `^sbp_(oauth_\|v0_)?[a-f0-9]{40}$`** (CLI-side validation). Local stack commands need Docker |
| neonctl | Y | Node | Bearer | `~/.config/neonctl/credentials.json`. `NEON_API_KEY` | console.neon.tech/api/v2 | browser OAuth (refresh) or API key | **A** (API key) | `neonctl connection-string` prints the DB password: a second-tier secret (4.9) |
| pscale (PlanetScale) | Y | Go | `Authorization: <id>:<token>` (service token) or OAuth Bearer | `~/.config/planetscale/`. `PLANETSCALE_SERVICE_TOKEN(_ID)` | api.planetscale.com | browser OAuth | **A** for the API | `pscale connect` / `shell` open a local tunnel that uses **mTLS** with certificates fetched from the API. Those need Route B |
| turso | Y | Go | Bearer (platform token) | `~/.config/turso/settings.json`. `TURSO_API_TOKEN` | api.turso.tech; DB hosts `*.turso.io` (libsql over HTTP/websocket, separate DB JWTs) | browser OAuth | **A** for the platform API | `db tokens create` mints DB tokens locally. `db shell` talks to the DB host directly [UNVERIFIED protocol] |
| psql | Y | C (libpq) | Postgres wire protocol: SCRAM/MD5 password; TLS through an in-protocol `SSLRequest` | `~/.pgpass`, `PGPASSWORD`, URI | DB host:5432 | – | **B**, or a Postgres-aware credential proxy | Not HTTP. A server-side PG proxy that authenticates upstream itself is a cleaner "Route A for Postgres" (as Teleport and StrongDM do) |
| mysql | Y | C | MySQL protocol (caching_sha2 / native password) | `~/.my.cnf`, `MYSQL_PWD` | :3306 | – | **B** / protocol proxy | Same as psql |
| mongosh | Y | Node | MongoDB wire protocol, SCRAM | connection string | :27017 or `+srv` (DNS SRV and TXT lookups) | – | **B** / protocol proxy | Helio wraps it server-side |
| redis-cli | Y | C | RESP `AUTH` command in-band; TLS optional | `REDISCLI_AUTH`, `-a` | :6379 | – | **B** / protocol proxy | – |
| atlas (MongoDB Atlas) | Y | Go | **HTTP Digest** (programmatic API keys) or OAuth client-credentials (service accounts) | `~/.config/atlascli/config.toml`. `MONGODB_ATLAS_PUBLIC_API_KEY` / `PRIVATE` | cloud.mongodb.com | browser or keys | **A+sign** (Digest is challenge-response) or A with service-account bearer | – |
| snowflake (`snow`) | Y | Python | Password session, **key-pair JWT signed locally**, OAuth, or PAT | `~/.snowflake/config.toml`. `SNOWFLAKE_*` | `<account>.snowflakecomputing.com` | many | **B** (A with a PAT is possible [UNVERIFIED]) | Session tokens are returned in responses |
| databricks | Y | Go | Bearer (PAT), or OAuth U2M with refresh | `~/.databrickscfg`, `~/.databricks/token-cache.json`. `DATABRICKS_HOST`/`TOKEN` | per-workspace host | browser OAuth or PAT | **A** (PAT) | Hosts are per user |
| upstash | Y | Go | Basic `email:apikey` | `UPSTASH_EMAIL`/`API_KEY` | api.upstash.com | paste | **A** (build Basic) | – |

### 2.5 Payments and SaaS

| Tool | Off. | Lang | Auth on the wire | Local store / env | Hosts | Login | Route | Notes |
|---|---|---|---|---|---|---|---|---|
| stripe | Y | Go | Bearer `sk_…`/`rk_…` (or Basic) | `~/.config/stripe/config.toml` (test-mode and live-mode keys). `STRIPE_API_KEY`, `--api-key` | api.stripe.com, files.stripe.com, dashboard.stripe.com (login); websocket host returned by `/v1/stripecli/sessions` | **browser pairing** (`stripe login` creates a restricted key) or key paste | **A** | **The placeholder must pass `validators.APIKey`**: at least 12 characters, at least 3 `_`-separated parts, prefix `sk`/`rk`/`rkcs`. Test vs live mode is read from the key, so it needs a placeholder like `sk_test_lyre…` / `rk_live_lyre…`. `stripe listen` posts `/v1/stripecli/sessions` with the key (swapped by the proxy), then opens a websocket that carries no API key (session id only). Its websocket dialer honors `HTTPS_PROXY` by hand (`wsDialThroughProxy`). `--print-secret` returns a `whsec_` signing secret |
| shopify | Y | Node | Several tokens: Identity, Partners, Admin API per store, Storefront; OAuth exchanges and refresh | `~/.config/shopify-cli-*` / Library prefs [UNVERIFIED]. `SHOPIFY_CLI_PARTNERS_TOKEN`, theme access passwords | accounts.shopify.com, partners.shopify.com, `*.myshopify.com`, app.shopify.com | browser OAuth | **B** (or a heavy A+mint) | The most complex auth in the set. `app dev` runs local tunnels and a local server |
| twilio | Y | Node (oclif) | **Basic** `APIKeySID:secret` | `~/.twilio-cli/config.json` plus keytar. `TWILIO_ACCOUNT_SID`, `TWILIO_API_KEY`, `TWILIO_API_SECRET` | `*.twilio.com` (api, messaging, verify, studio, …) | paste | **A** (build Basic) | Many subdomains, so it needs a wildcard host binding |
| sentry-cli | Y | Rust (libcurl, static OpenSSL on Linux) | Bearer | `~/.sentryclirc`. `SENTRY_AUTH_TOKEN`, `SENTRY_URL` | sentry.io, `us.sentry.io` / `de.sentry.io` region hosts, self-hosted | token paste; `sentry-cli login` opens the browser to create a token | **A** | libcurl honors `SSL_CERT_FILE` / `CURL_CA_BUNDLE` [UNVERIFIED with static OpenSSL]. Mostly used in CI |
| linear | **C** (schpet/linear-cli, Rust, 1.1k stars; no official CLI) | Rust | `Authorization: <key>` (**no "Bearer"** for personal keys) | `LINEAR_API_KEY` | api.linear.app/graphql | paste | **A** | Linear has an official MCP server but no official CLI |
| notion (`ntn`) | Y (beta, 2026-05) | Node [UNVERIFIED] | Bearer (integration token or OAuth); `Notion-Version` header | `ntn login` [UNVERIFIED store] | api.notion.com | browser login | **A** [UNVERIFIED] | New, aimed at agents, auth "a little wonky" early on |
| slack | Y (slackapi/slack-cli, Go) | Go | `xoxp`/`xoxb` Bearer, token rotation | `~/.slack/credentials.json` | slack.com/api, wss for `slack run` | `slack login` (paste `/slackauthticket` in Slack) | **A** (with rotation, A+mint) | It is a platform-app development tool, not a "post a message" CLI. Agents mostly use curl or the API. [UNVERIFIED] whether a 2026 general Slack CLI exists |
| jira / confluence (`acli`) | Y (Atlassian, closed-source Go) | Go | Basic `email:api_token`, or OAuth Bearer | [UNVERIFIED store]. Token passed on stdin with `--token` | `<site>.atlassian.net`, api.atlassian.com | API token or browser OAuth | **A** (build Basic; hosts per site) | Community `jira-cli` (ankitpokhrel) uses `JIRA_API_TOKEN` |
| datadog (`pup`, `datadog-ci`) | Y | pup Rust (rustls, keyring); datadog-ci Node | **Two headers**: `DD-API-KEY` and `DD-APPLICATION-KEY`; pup also does OAuth2 + PKCE with refresh | keyring; `DD_API_KEY`, `DD_APP_KEY`, `DD_SITE` | `api.<site>` (datadoghq.com, .eu, us3/us5, ap1, gov) | browser OAuth or keys | **A** (keys); A+mint for OAuth | pup's websocket uses `rustls-tls-native-roots`. [UNVERIFIED] whether the main datadog-api-client rustls feature uses webpki roots, which would ignore Lyrebird's CA |
| twilio-like SaaS (postman, zendesk, todoist, pipedream, zapier, okta, auth0) | Y | various | header token / Basic | env | 1–2 hosts | paste | **A** | Long tail from the 1Password list |

### 2.6 AI

| Tool | Off. | Lang | Auth on the wire | Local store / env | Hosts | Login | Route | Notes |
|---|---|---|---|---|---|---|---|---|
| openai | Y (openai/openai-cli, Go, 2026) | Go | Bearer | `OPENAI_API_KEY` | api.openai.com | key paste [UNVERIFIED login command] | **A** | The legacy `openai` command from the Python SDK also exists |
| ant (Anthropic) | Y (anthropics/anthropic-cli, Go, 2026) | Go | **`x-api-key: …`** (not Authorization); OAuth for `ant auth login` | `ANTHROPIC_API_KEY`, `--api-key-stdin`, profiles | api.anthropic.com; also Bedrock, Vertex, Foundry gateways | `ant auth login` or key | **A** | Also routes through AWS (SigV4) or Google (ADC), which would bring in those routes' problems |
| hf (Hugging Face) | Y | Python (huggingface_hub) plus Rust `hf_xet` | Bearer `hf_…` | `~/.cache/huggingface/token`. `HF_TOKEN` | huggingface.co; LFS/Xet CDN hosts (`cdn-lfs*.hf.co`, `cas-bridge.xethub.hf.co`, `cas-server.xethub.hf.co`) | token paste | **A** | Large downloads go to CDN hosts through signed redirects (no token needed). Xet uploads use short-lived tokens returned by the Hub. The proxy would carry multi-GB transfers unless the CDN hosts bypass it (4.10). [UNVERIFIED] which CA store `hf_xet` uses |
| replicate | Y (Go, 93 stars) | Go | Bearer | `REPLICATE_API_TOKEN` | api.replicate.com | paste | **A** | Low use |
| modal | Y | Python | token id plus secret in **gRPC** metadata | `~/.modal.toml`. `MODAL_TOKEN_ID`/`SECRET` | api.modal.com (gRPC over HTTP/2) | browser | **A** only if the proxy handles HTTP/2 gRPC | 46.8M PyPI a month. A good test of gRPC support |

### 2.7 Package registries

| Tool | Off. | Lang | Auth on the wire | Local store / env | Hosts | Login | Route | Notes |
|---|---|---|---|---|---|---|---|---|
| npm | Y | Node | Bearer from `_authToken` | `~/.npmrc` (`//registry.npmjs.org/:_authToken=`). `NPM_TOKEN` via `.npmrc` interpolation | registry.npmjs.org | web login; granular tokens | **A** | npm has its own proxy and CA handling (`https-proxy`, `cafile`, honors env `HTTPS_PROXY`). `publish` may need an OTP (2FA) |
| twine / pip / uv | Y | Python | **Basic** `__token__:pypi-…` | `~/.pypirc`, `TWINE_PASSWORD`, `UV_PUBLISH_TOKEN`; keyring | upload.pypi.org | token paste | **A** (build Basic) | Private indexes often put credentials **in the index URL** (4.8). Trusted publishing (OIDC) needs no token in CI |
| cargo | Y | Rust (libcurl) | `Authorization: <token>` (raw, no scheme) | `~/.cargo/credentials.toml`. `CARGO_REGISTRY_TOKEN` | crates.io | paste | **A** | Uses `CARGO_HTTP_CAINFO` |
| docker | Y | Go | Registry token flow: Basic to the auth service, then Bearer per scope | `~/.docker/config.json` / credential helpers | registry-1.docker.io, auth.docker.io, ghcr.io, … | `docker login` | **A** at the daemon, not the CLI | **The daemon does pulls and pushes, not the CLI** (4.4) |

### 2.8 Infrastructure as code and Kubernetes

| Tool | Off. | Lang | Auth on the wire | Local store / env | Hosts | Login | Route | Notes |
|---|---|---|---|---|---|---|---|---|
| terraform / tofu | Y | Go | Its own backend: `TF_TOKEN_app_terraform_io` Bearer. **Each provider plugin is a separate binary with that provider's auth** (SigV4, Google OAuth, Bearer, …) | `~/.terraform.d/credentials.tfrc.json` | registry.terraform.io, app.terraform.io, plus every provider's API | `terraform login` (browser) | **A** for header-token providers and TFC; **B** for the whole run when AWS/GCP providers are involved | Providers inherit the environment, so they inherit Lyrebird's proxy. Coverage equals coverage of the providers' APIs |
| pulumi | Y | Go plus language hosts (Node/Python/Go) | `Authorization: token …` to Pulumi Cloud; providers as above | `~/.pulumi/credentials.json`. `PULUMI_ACCESS_TOKEN` | api.pulumi.com plus providers | browser or paste | Same as terraform | Language runtimes add their own CA rules |
| kubectl | Y | Go | Bearer token, **client certificates (mTLS)**, or **exec plugins** (`aws eks get-token`, `gke-gcloud-auth-plugin`, `kubelogin`) | `~/.kube/config` (includes `certificate-authority-data`, the cluster CA) | the API server (often a private IP or endpoint) | exec plugin or OIDC | **A** for token or client-certificate clusters; EKS and GKE depend on aws/gcloud support | Lyrebird writes the kubeconfig, so it can point `certificate-authority-data` at its own CA and set `proxy-url`. Since 1.30–1.31 `exec`/`attach`/`port-forward` use **WebSockets** (earlier SPDY) [UNVERIFIED exact version]. Private API servers need the proxy to reach them |
| helm | Y | Go | kubeconfig; OCI registries (Basic/Bearer) | `~/.config/helm/registry/config.json` | cluster plus registries | – | Same as kubectl | – |
| argocd | Y | Go | Bearer JWT; **gRPC** (or grpc-web) | `~/.config/argocd/config` | the Argo server | password / SSO | **A** if gRPC is handled | – |

### 2.9 Secrets managers

| Tool | Off. | Lang | Auth on the wire | Local store / env | Hosts | Route | Notes |
|---|---|---|---|---|---|---|---|
| op (1Password) | Y | Go (closed) | SRP session plus **end-to-end encrypted payloads**; service-account tokens contain key material | `~/.config/op`. `OP_SERVICE_ACCOUNT_TOKEN` | `*.1password.com` | **B** only | A proxy cannot swap anything: the "credential" is a decryption key |
| vault / openbao | Y | Go | `X-Vault-Token` header | `~/.vault-token`. `VAULT_TOKEN`, `VAULT_CACERT` | self-hosted | **A** technically | See below |
| doppler | Y | Go | Bearer | `~/.doppler/.doppler.yaml`. `DOPPLER_TOKEN` | api.doppler.com | **A** technically | `doppler run` puts every secret into the local environment |

The whole purpose of these tools is to bring secrets to the local machine, which conflicts with requirement 2. Recommendation: do not include them early. If they are included, document that their output is secret material.

### 2.10 Excluded

- **ngrok, cloudflared, tailscale.** Their own tunnel protocols. The tunnel must end locally, so Route B makes no sense. ngrok also pins its own CA for the tunnel connection [UNVERIFIED for current agent versions].
- **ssh, scp, git over SSH.** Route B, or a separate SSH-certificate product.
- **Agent CLIs themselves** (claude, codex, gemini, cursor, opencode). Their model keys could be proxied with Route A (header tokens). That is a separate product decision, and many have subscription OAuth with refresh.

---

## 3. Recommendation

### 3.1 First set: Route A

Criteria:

- An official, widely used CLI that agents already call.
- A single static token in a header, with no client-side signing.
- One or a few fixed hosts.
- A runtime whose CA store can be overridden: Go on Linux, or Node with `NODE_EXTRA_CA_CERTS`.
- An API key paste login (no OAuth app registration needed).

| # | Tool | Why |
|---|---|---|
| 1 | **gh** (with git over HTTPS) | Most installed credentialed CLI (3.27M brew/yr, 47k stars), the most used by coding agents, and the main target of injection incidents. A static token. Exercises the "build Basic for git" case early |
| 2 | **stripe** | The example in the product doc. Bearer key. Exercises placeholder-format validation (`sk_test_…`), a websocket (`listen`), and live vs test mode |
| 3 | **vercel** | 23.9M npm a month; agents deploy with it. Bearer token. Exercises the Node proxy and CA problems (4.1) |
| 4 | **supabase** (Management API commands) | 37.9M npm a month, high agent demand (skills, Helio wraps it). Exercises token-regex placeholders. DB commands are explicitly deferred |
| 5 | **wrangler** (API-token mode) | Huge install base (204M npm a month), Cloudflare-heavy agent workflows. Bearer token. OAuth mode later with A+mint |
| 6 | **npm** (publish / private registries) | The registry token is a classic exfiltration target (supply-chain attacks). Bearer token, one host |
| 7 | **hf** | A Python runtime (tests `REQUESTS_CA_BUNDLE`/`SSL_CERT_FILE`). Bearer token. Exercises the CDN-redirect / multi-host pattern |
| 8 | **ant** and **openai** | Tiny surface (single Bearer or `x-api-key` header). New, official, agent-targeted. Prove a non-Authorization header works |
| 9 | **doctl** or **hcloud** or **flyctl** (API only) | A cloud CLI that fits Route A cleanly. flyctl is the most popular of the three (194k brew/yr) but carries WireGuard caveats. doctl and hcloud are trivial |
| 10 | **sentry-cli** or **linear-cli** | Rust runtimes (libcurl / reqwest). Covers a different TLS stack |

A minimum first cut of five: **gh, stripe, vercel, supabase, wrangler**. Together they cover Go, Node, two credential-format validators, git Basic, and a websocket.

### 3.2 Second set: Route B or re-signing / minting

| Tool | Mechanism | Why it is worth the work |
|---|---|---|
| **aws** | B; or A+sign for header-signed APIs | The second most popular credentialed CLI (2.33M brew/yr, 86M PyPI a month) and the highest-value credential. Re-signing covers most API calls but not presigning (`s3 presign`, `eks get-token`, RDS IAM), so B is the complete answer and A+sign is the faster, more faithful one. Open question 2 stays open: probably A+sign for API calls plus a list of commands that go to B |
| **gcloud** (and firebase) | A+mint through `CLOUDSDK_AUTH_ACCESS_TOKEN_FILE`; B as fallback | 605k brew/yr. The refresh token stays on the server. Worth a spike before choosing B |
| **az** | B (or A+mint with token-endpoint emulation) | Multiple audiences and MSAL caching. Azure skills are very popular |
| **kubectl / helm** | A (Lyrebird-written kubeconfig with its own CA and `proxy-url`) for token clusters; depends on aws/gcloud for EKS/GKE | 549k / 499k brew/yr. Websocket and SPDY `exec` must pass through |
| **psql / mysql / mongosh / redis-cli** | B, or protocol-aware server proxies | High use (libpq 516k brew/yr). Supabase, Neon and PlanetScale DB commands depend on this |
| **terraform / pulumi** | B for runs that need cloud providers | Coverage follows the providers |
| **shopify** | B | Multi-token OAuth |
| **atlas, akamai** | A+sign (HTTP Digest, EdgeGrid signing) | Small and well-defined signing schemes; good test cases for the re-signing plug-in interface |

---

## 4. Design gotchas

### 4.1 Tools that ignore HTTPS_PROXY

- **Node**: the built-in `fetch`/undici and `node:https` ignore `HTTPS_PROXY` unless the user sets `NODE_USE_ENV_PROXY=1` (or passes `--use-env-proxy`). That works for fetch on v22.21+/v24.0+ and for http/https on v22.21+/v24.5+ ([Node docs](https://nodejs.org/learn/http/enterprise-network-configuration)). Some Node CLIs add their own proxy agents (npm does; wrangler documents `HTTPS_PROXY`); others do not [UNVERIFIED per tool]. Lyrebird should set `NODE_USE_ENV_PROXY=1` and test each Node tool. For older pinned Node versions, the fallback is a preload (`--require` an undici `EnvHttpProxyAgent` global dispatcher) through `NODE_OPTIONS`.
- **Go**: `http.ProxyFromEnvironment` is the default, but custom transports and websocket dialers may skip it. stripe-cli handles it by hand (`wsDialThroughProxy`); others may not.
- **Rust**: reqwest honors env proxies by default; tungstenite websockets do not unless wired up.
- **Child processes and the daemon**: `NO_PROXY` set by the user or the sandbox can exempt hosts. Docker pulls happen in the daemon (4.4).
- **A backstop for everything**: transparent interception at the sandbox network layer (DNS or iptables redirect to the proxy), the mechanism E2B and Vercel sandboxes use. Lyrebird probably needs this mode in addition to `HTTPS_PROXY`.

### 4.2 Trust stores and pinning

How to make each runtime trust Lyrebird's CA:

- **Go**: on Linux, `SSL_CERT_FILE` / `SSL_CERT_DIR` work. On macOS, Go uses the platform verifier, so the CA must go into the Keychain [UNVERIFIED that `SSL_CERT_FILE` is ignored on darwin].
- **Node**: bundles its own roots. Use `NODE_EXTRA_CA_CERTS`, or `--use-system-ca` on recent versions.
- **Python**:
  - requests/certifi: `REQUESTS_CA_BUNDLE`.
  - httpx: `SSL_CERT_FILE`.
  - Newer pip uses truststore [UNVERIFIED default].
- **Bundled Python**: AWS CLI v2 bundles its own Python and certs, so it needs `AWS_CA_BUNDLE`. gcloud needs `CLOUDSDK_CORE_CUSTOM_CA_CERTS_FILE`.
- **Rust**: `rustls-native-certs` / platform verifier read the system store and `SSL_CERT_FILE`. Builds with **`webpki-roots` embed Mozilla's roots and cannot be told to trust another CA**. For Route A this acts like pinning. railway uses native roots. For pup and gws the TLS feature was not fully determined [UNVERIFIED].
- **Others**: libcurl uses `CURL_CA_BUNDLE`, cargo uses `CARGO_HTTP_CAINFO`, git uses `GIT_SSL_CAINFO`, kubectl uses `certificate-authority-data` in the kubeconfig. Java and Deno have their own rules.

The tool definition should list the CA variable(s) for each tool. Lyrebird should also install the CA into the system store when it can.

**True pinning** was not found among the candidates' API traffic. Two caveats: closed binaries (acli, op) are [UNVERIFIED], and op is end-to-end encrypted anyway. ngrok, cloudflared and tailscale use their own protocols and are excluded.

### 4.3 Non-HTTP protocols, gRPC and websockets

- **gRPC over HTTP/2** (modal, argocd, some Google APIs, temporal): the proxy must speak HTTP/2 end to end and keep trailers.
- **Websockets**: stripe listen, wrangler tail/dev, railway logs/ssh, kubectl exec (newer versions), slack run. The proxy must allow `Upgrade`. Where the handshake carries the credential, it must swap it there too.
- **SPDY**: older kubectl versions.
- **WireGuard / UDP**: flyctl ssh/proxy/console and possibly its remote builder.
- **Database wire protocols and SSH**: Route B or protocol-specific proxies.

### 4.4 The CLI is not always the process that makes the request

- **docker**: the CLI hands work to dockerd, so the proxy and CA settings have to be on the daemon, and the registry credential comes from the CLI's credential helper.
- **terraform and pulumi**: providers are child processes.
- **kubectl**: exec plugins run other tools (`aws eks get-token` needs real SigV4 to presign).
- **gh**: calls `git`, which calls `gh auth git-credential`.
- **supabase and wrangler**: start Docker, workerd or esbuild.

The environment is inherited, which is good for coverage. But it also means **any process in the session that reaches a bound host gets the real credential applied**. A `curl api.github.com` typed by the agent works as well as `gh` does. Binding by host alone cannot tell "the gh binary" from "the agent". That is acceptable under "prevents theft, not misuse", but the docs should say so.

The local client's own token for authenticating to the proxy is itself a bearer credential on the machine. It should be short-lived and bound to the session or sandbox (for example by source address or mTLS from the sandbox), or stealing it re-creates the original problem one step removed.

### 4.5 Placeholders must pass local validation

- **stripe**: the key must be at least 12 characters, have at least 3 `_` parts, and start with `sk`/`rk`/`rkcs`. The mode (test or live) is read from the key.
- **supabase**: `^sbp_(oauth_|v0_)?[a-f0-9]{40}$`.

Some tools decode JWT tokens locally to read the expiry or account (likely shopify, firebase, Vercel OAuth, turso DB tokens) [UNVERIFIED per tool]. The placeholder must be a well-formed JWT with a long expiry and the right claims.

The tool definition therefore needs a **placeholder template**, not one fixed fake string. The server must also recognise placeholders and never forward them upstream unreplaced.

### 4.6 OAuth tokens that refresh

wrangler (OAuth mode), Vercel OAuth, pup, glab OAuth, gcloud, az, firebase, gws, shopify and Notion all refresh tokens.

- If the local tool holds a refresh token, that refresh token is a long-lived credential on the machine.
- Two options:
  - **Static-token mode**: use the tool's "use this access token" switch (`CLOUDSDK_AUTH_ACCESS_TOKEN_FILE`, `GOOGLE_WORKSPACE_CLI_TOKEN`, API-token modes) with a non-expiring placeholder.
  - **Token-endpoint emulation**: the proxy intercepts the provider's token endpoint (oauth2.googleapis.com, login.microsoftonline.com, dash.cloudflare.com/oauth2/token, …) and answers with placeholder access and refresh tokens. It mints real ones server-side.
- Login in either case: the server runs the OAuth flow, so the redirect or device code goes to the server. That needs a registered OAuth app per provider (or reuse of the CLI's public client id, which may break the provider's terms [UNVERIFIED per provider]).

### 4.7 Request signing

- **AWS SigV4**: the signature covers the host, the date, and selected headers.
  - Re-signing requires the proxy to parse the region and service from the host or scope.
  - For S3, the body hash: the AWS CLI often sends `UNSIGNED-PAYLOAD` or `STREAMING-UNSIGNED-PAYLOAD-TRAILER` (CRC checksums) over HTTPS [UNVERIFIED for all operations]. Signed `aws-chunked` streaming (`STREAMING-AWS4-HMAC-SHA256-PAYLOAD`) would make the proxy re-sign every chunk.
  - Client-side presigned URLs cannot be fixed by a proxy, because the URL leaves the tool.
- **Other schemes**: MongoDB Atlas Digest, Akamai EdgeGrid and Snowflake key-pair JWT are other signing schemes. Re-signing should be a plug-in per scheme.

### 4.8 Credentials outside the Authorization header

- **Other headers**: `x-api-key` (Anthropic), `PRIVATE-TOKEN` (GitLab), `X-Vault-Token`, `Project-Access-Token` (Railway), `DD-API-KEY` plus `DD-APPLICATION-KEY` (Datadog: two values at once).
- **Raw tokens with no scheme**: `Authorization: <key>` (Linear, cargo).
- **Basic values the server must build**: git, twine, twilio, upstash, atlassian.
- **URLs and query strings**: `pip --index-url https://user:token@…`, git remotes with embedded tokens, Google API keys `?key=`, bot tokens in paths (Telegram), webhook URLs (Slack, Discord).
- **Request bodies**: OAuth refresh requests, legacy Slack `token=` form fields.

The binding model needs `{host pattern, location: header|basic|query|path|body, name, template}`, and possibly several bindings per tool.

### 4.9 Second-tier secrets in responses

Many CLIs legitimately fetch other secrets and print or write them locally:

- `vercel env pull`, `netlify env:list`
- `neonctl connection-string`, `supabase projects api-keys`, `turso db tokens create`
- `stripe listen --print-secret`
- `aws configure export-credentials`, `aws sts get-session-token`
- `gh auth token` (harmless here: it prints the placeholder)
- `doppler`, `vault`, `op`

Route A cannot stop these without response rules. This is the "echoed values return" limit in a wider form. The server's request log and rules (open question 4) should be able to flag or block them per tool.

### 4.10 Several hosts, user-chosen hosts, and bulk data

- **Hosts chosen by the user**: GHES, self-hosted GitLab, Sentry, Vault, Databricks workspaces, `<site>.atlassian.net`, `<account>.snowflakecomputing.com`, `*.myshopify.com`. The host binding has to be set at login, not fixed in the definition.
- **Wildcards**: twilio, AWS and Google APIs need host patterns.
- **Bulk data**: Hugging Face CDN downloads, S3 transfers, GitHub release assets and Docker layers are large. They usually go to signed URLs on separate hosts that need no credential. Those hosts should **bypass** the remote proxy (through `NO_PROXY`), or the proxy becomes a bandwidth bottleneck and a cost.
- **Telemetry and update checks** (vercel, wrangler, gh, npm update-notifier) go to unbound hosts and can bypass or pass through.

### 4.11 mTLS

- kubectl clusters that use client certificates.
- `pscale connect` (database certificates fetched from the API).
- Vault certificate auth.
- Docker TLS daemons.
- Kafka/Confluent.

With Route A the proxy can present the client certificate on the upstream leg. The local tool must then not be configured with one, and some tools refuse to start without one. Kafka is not HTTP anyway.

### 4.12 A generic `curl` / HTTP binding

Most SaaS demand (Helio's 144 service wrappers, Linear without an official CLI, Slack, Notion before `ntn`) is "call this REST API with my token". Binding hosts for `curl` and `httpie` (Route A with no tool install) would cover that long tail cheaply. It is also exactly what sandbox egress proxies already offer, so it should be a by-product of Route A, not a separate feature.

---

## Sources

- 1Password Shell Plugins: https://github.com/1Password/shell-plugins (the `plugins/` listing)
- heliohq/anycli: https://github.com/heliohq/anycli (`definitions/tools/*.json`, README)
- datawhalechina/anycli: https://github.com/datawhalechina/anycli (`scripts/catalog.ts`)
- TraceLab Bash analysis: https://syfi.cs.washington.edu/blog/2026-07-24-tracelab-bash/
- MCP vs CLI: https://www.firecrawl.dev/blog/mcp-vs-cli, https://getunblocked.com/blog/when-to-use-mcp-vs-cli/, https://arxiv.org/html/2610.30157
- skills.sh leaderboard: https://skills.sh/
- Notion CLI: https://developers.notion.com/cli/get-started/overview, https://www.notion.com/releases/2026-05-13
- Vercel login change: https://vercel.com/changelog/new-vercel-cli-login-flow
- Node proxy support: https://nodejs.org/learn/http/enterprise-network-configuration
- Atlassian acli: https://developer.atlassian.com/cloud/acli/reference/commands/jira-auth-login/
- Source read on GitHub: `stripe/stripe-cli` `pkg/validators/validate.go`, `pkg/websocket/client.go`, `pkg/stripeauth/client.go`; `supabase/cli` `apps/cli/src/auth/access-token.ts`; Cargo.toml of `railwayapp/cli`, `DataDog/pup`, `getsentry/sentry-cli`; READMEs of `anthropics/anthropic-cli`, `openai/openai-cli`, `DataDog/pup`, `googleworkspace/cli`
- Popularity: GitHub API (stars), api.npmjs.org (last month), formulae.brew.sh analytics (365 days), pypistats.org (last month), all fetched 2026-12-04
