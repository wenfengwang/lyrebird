# Lyrebird: credentialed CLIs on Homebrew, and services that need a first-party CLI

This note has two parts. Part 1 goes through the Homebrew install analytics and lists every command-line tool that needs a login to a remote service to be useful. Part 2 looks for popular services that have no official CLI (or only a CLI for building apps on them), as candidates for Lyrebird to write its own.

Terms are the same as in `docs/product.md` and `00-cli-survey.md`:

- **A**: the official binary runs locally with a placeholder credential; the remote proxy replaces the placeholder with the real value in a header.
- **A+resign**: Route A, but the proxy has to compute the value instead of copying a fixed string. This covers signing each request (AWS SigV4, Oracle HTTP Signatures, Alibaba signatures, HTTP Digest, locally signed JWTs) and minting short-lived OAuth access tokens from a refresh token held on the server (marked "mint").
- **B**: the command runs on the server; the local tool is a shell that streams input, output and the exit code.
- **unclear**: neither route obviously fits; needs a closer look.

Numbers were collected on 2026-12-04. Anything not checked against a primary source is marked [UNVERIFIED].

---

## Part 1. Credentialed CLIs in the Homebrew analytics

### 1.1 Data and method

- Source: Homebrew "install on request" analytics for the 365 days ending 2026-12-04, files `data/formula-365d-10k.tsv` (972 formulae with at least 10,000 installs) and `data/cask-365d-10k.tsv` (336 casks).
- Kept: a CLI that needs an account, API key, token, OAuth login, cloud credential, database password or registry login to do its normal job.
- Excluded: libraries, languages and compilers; generic tools with no service account (jq, ripgrep, ffmpeg); desktop apps shipped as casks; tools whose only secret is local (gnupg, age, git-crypt, ykman, pinentry); tools that only manage local clusters or VMs (kind, k3d, minikube, colima, lima).
- One tool installed under several Homebrew names (for example `opencode`, `sst/tap/opencode`, `anomalyco/tap/opencode`) is one row, with the names and their counts listed and the total used for sorting.
- "Official" means published by the company that runs the service. A tool from the vendor of a client (for example Charm's `crush`, which calls other companies' LLM APIs) is marked as not official for the service.

### 1.2 Summary

143 tools kept (some under several Homebrew names), with 23.4 million installs between them. A further 60 or so names are listed as borderline in 1.4.

By category:

| Category | Tools | Installs (365d, summed) |
|---|---|---|
| AI agents & LLM CLIs | 22 | 6,151,192 |
| Code hosting | 7 | 5,345,314 |
| Cloud | 20 | 4,268,625 |
| Kubernetes | 16 | 1,903,993 |
| Deploy & dev platforms | 14 | 838,936 |
| Productivity & SaaS | 11 | 837,217 |
| Tunnels | 2 | 775,894 |
| Databases | 15 | 680,482 |
| Infrastructure as code | 6 | 650,919 |
| Secrets | 5 | 587,037 |
| SSH & remote hosts | 6 | 488,877 |
| Registries | 5 | 329,462 |
| Storage & transfer | 3 | 270,834 |
| Apple & mobile | 3 | 181,478 |
| Security scanning | 4 | 135,780 |
| CI | 2 | 50,168 |
| Observability | 2 | 34,971 |
| **Total** | **143** | **23,531,179** |

By the route that fits first (counting each tool once):

| Route | Tools | Installs (365d, summed) |
|---|---|---|
| A | 71 | 11.0M |
| A+resign (signing or minting) | 25 | 8.1M |
| B | 40 | 3.4M |
| unclear | 6 | 0.9M |
| out of scope (mosh) | 1 | 0.06M |

What stands out:

- **AI coding agents are now the largest credentialed category.** codex (1.67M), claude-code (1.48M across two casks), gemini-cli (0.71M), opencode (1.29M across four names) and copilot-cli (0.27M) together pass gh. Their credential is a subscription OAuth login with a refresh token, or an API key. A stolen subscription token is spendable, so they belong in Lyrebird's scope, and most need the "mint" variant of A+resign.
- **gh, awscli and git are still the top three single developer CLIs.** Azure CLI (0.40M across formula and cask) and gcloud (0.60M) follow. Of the big four clouds only DigitalOcean-style bearer CLIs are plain A; AWS, Azure and Google need signing or minting.
- **Kubernetes is one credential shared by many tools.** kubectl, helm, k9s, flux, argocd, istioctl, stern and others all read the same kubeconfig. Supporting kubeconfig once covers 16 tools and 1.9M installs.
- **Database clients are all Route B** (psql via libpq, mongosh, mysql-client, sqlcmd, pgcli, mycli). Their protocols are not HTTP.
- **Personal-assistant CLIs have appeared**: gogcli (Google Workspace, 239k across three names, community), googleworkspace-cli (19k), himalaya (email, 117k), xurl (X, 115k), wacli (WhatsApp, 73k), sag (ElevenLabs, 79k), goplaces (82k). This is demand for exactly the services Part 2 is about.

### 1.3 Kept tools, sorted by installs

Installs are 365-day "install on request" counts. For tools with several names, each name's count is shown and the row total is in the installs column.

| # | Homebrew name | Installs (365d) | Service | Official | Auth on the wire | Route | Note |
|---|---|---|---|---|---|---|---|
| 1 | gh | 3,262,460 | GitHub | yes | bearer (`Authorization: token`); git over HTTPS as Basic | A | Best first tool; also serves as git credential helper |
| 2 | awscli | 2,313,739 | AWS | yes | SigV4 signing | A+resign / B | Presigned URLs (`s3 presign`, `eks get-token`) break re-signing |
| 3 | codex (cask) | 1,668,824 | OpenAI (ChatGPT plan or API) | yes | OAuth with refresh (ChatGPT login) or bearer API key | A+resign (mint) / A | Largest credentialed cask |
| 4 | claude-code (cask) 1,280,222 + claude-code@latest (cask) 196,834 | 1,477,056 | Anthropic (Claude plan or API) | yes | OAuth with refresh (bearer) or custom header `x-api-key` | A+resign (mint) / A |  |
| 5 | git | 1,357,317 | Any git host (transport) | yes | Basic over HTTPS; SSH | A (HTTPS) / B or out of scope (SSH) | Server builds `Basic base64(user:token)`; SSH remotes need Route B |
| 6 | anomalyco/tap/opencode 688,226 + opencode 434,545 + sst/tap/opencode 58,235 + anomalyco/tap/opencode-v2 105,655 | 1,286,661 | Many LLM providers | no (third-party agent) | per provider: bearer / `x-api-key` / OAuth with refresh | A / A+resign | Four Homebrew names for the same tool |
| 7 | gemini-cli | 710,134 | Google Gemini | yes | OAuth with refresh, or `x-goog-api-key` | A+resign (mint) / A |  |
| 8 | gcloud-cli (cask) | 604,661 | Google Cloud | yes | OAuth with refresh (bearer `ya29`) | A+resign (mint) / B | Static token via `CLOUDSDK_AUTH_ACCESS_TOKEN_FILE` placeholder |
| 9 | helm 489,789 + helm@3 17,899 | 507,688 | Kubernetes + OCI chart registries | yes | kube credentials + registry Basic → bearer | A | Registry token endpoints need server-built Basic |
| 10 | kubernetes-cli | 492,225 | Any Kubernetes cluster | yes | bearer, client certificate (mTLS), or exec plugin | A (proxy presents client cert) / B | exec/attach/port-forward use WebSocket or SPDY upgrades; kubeconfig CA must be swapped |
| 11 | ngrok (cask) 358,556 + ngrok/ngrok/ngrok (cask) 80,654 | 439,210 | ngrok | yes | authtoken inside ngrok's own agent protocol over TLS; `ngrok api` uses bearer | unclear (tunnel) / A (api) | Agent connects to ngrok edge, not an HTTP API |
| 12 | glab | 420,810 | GitLab | yes | custom header `PRIVATE-TOKEN` (PAT) or bearer (OAuth with refresh) | A | Self-managed GitLab hosts are common; prefer PAT, OAuth needs minting |
| 13 | 1password-cli (cask) | 412,683 | 1Password | yes | SRP session + end-to-end encryption | B | Decryption needs the secret key; returns secrets locally anyway |
| 14 | homebrew/cask/azure-cli 302,542 + azure-cli (cask) 102,417 | 404,959 | Microsoft Azure | yes | OAuth with refresh (MSAL bearer, several audiences) | B / A+resign (mint) | Formula entry is the cask alias; MSAL refresh at login.microsoftonline.com |
| 15 | hashicorp/tap/terraform 303,846 + terraform 34,184 | 338,030 | HCP Terraform + every cloud provider | yes | bearer for HCP + provider credentials (SigV4 etc.) | B |  |
| 16 | cloudflared | 336,684 | Cloudflare Tunnel / Access | yes | tunnel token or origin cert over QUIC/HTTP2; Access JWT | unclear | A local connector by design |
| 17 | copilot-cli (cask) | 271,409 | GitHub Copilot | yes | GitHub OAuth token exchanged for short-lived Copilot token | A+resign (mint) |  |
| 18 | libpq | 266,461 | PostgreSQL servers (psql) | yes | DB protocol (password / SCRAM / client cert) | B | Install path for psql without a server |
| 19 | git-lfs | 251,892 | Git LFS on GitHub/GitLab/etc. | yes | Basic from git credentials; bearer from `git-lfs-authenticate` over SSH | A | Rides the git credential; object downloads go to presigned storage URLs |
| 20 | steipete/tap/gogcli 170,109 + gogcli 45,348 + openclaw/tap/gogcli 23,729 | 239,186 | Google Workspace (Gmail, Calendar, Drive, …) | no (community, Peter Steinberger) | OAuth with refresh (Google bearer) | A+resign (mint) | Three names, 239k combined: high demand for a Workspace CLI |
| 21 | ansible | 235,072 | Remote hosts (SSH) + cloud modules | yes | SSH; cloud APIs per module | B | Credential is SSH key + vault password |
| 22 | rclone | 229,672 | 70+ storage backends (S3, Drive, Dropbox, …) | no (community) | per backend: SigV4, OAuth with refresh, Basic, SFTP | B | Mixed auth; mounts need local FUSE |
| 23 | supabase/tap/supabase 158,905 + supabase 58,826 | 217,731 | Supabase | yes | bearer (`sbp_` token) | A (API) / B (`db` commands use Postgres) |  |
| 24 | k9s 155,181 + derailed/k9s/k9s 43,397 | 198,578 | Any Kubernetes cluster | no (community) | kube credentials | A | TUI; strong case for Route A (local terminal unchanged) |
| 25 | flyctl | 193,769 | Fly.io | yes | bearer / `FlyV1` macaroon | A (API) / B (ssh, proxy, console) | WireGuard for ssh/proxy |
| 26 | fluxcd/tap/flux | 147,791 | Kubernetes (Flux GitOps) | yes | kube credentials | A | Bootstrap also needs a GitHub/GitLab token |
| 27 | argocd | 146,292 | Argo CD | yes | bearer (session JWT) over gRPC / gRPC-web | A | Use `--grpc-web` so it is plain HTTPS; `--core` mode uses kube credentials |
| 28 | fastlane | 145,182 | App Store Connect / Google Play | no (community, now Mobile Native Foundation) | JWT (ES256) from API key, or Apple ID session; Google service account | A+resign (JWT) / B (Apple ID) |  |
| 29 | stripe/stripe-cli/stripe 105,379 + stripe-cli 26,655 | 132,034 | Stripe | yes | Basic with `sk_` key as user, or bearer | A | `stripe listen` uses WebSocket |
| 30 | session-manager-plugin (cask) | 121,381 | AWS Systems Manager sessions | yes | SigV4-signed WebSocket stream | B | Invoked by `aws ssm start-session`; interactive shell over WebSocket |
| 31 | can1357/tap/omp | 120,075 | Many LLM providers | no (third-party agent) | per provider | A |  |
| 32 | oras | 118,278 | OCI registries | yes | Basic → bearer token exchange | A | Server builds Basic for the token endpoint |
| 33 | himalaya | 117,106 | Email (IMAP/SMTP; Gmail, Outlook) | no (community) | IMAP/SMTP login (password or XOAUTH2) | B | Non-HTTP protocol |
| 34 | xdevplatform/tap/xurl (cask) | 115,039 | X (Twitter) API | yes | OAuth 2 with refresh, OAuth 1.0a signing, or app bearer | A+resign | curl-like; official |
| 35 | sshpass 81,514 + hudochenkov/sshpass/sshpass 33,043 | 114,557 | Remote hosts | no | SSH password | B |  |
| 36 | terragrunt | 113,230 | Wraps terraform/tofu | no (community) | provider credentials | B |  |
| 37 | tilt | 111,928 | Kubernetes dev loops | yes | kube + registry credentials | A | Often used with local clusters (then no remote credential) |
| 38 | metalbear-co/mirrord/mirrord | 106,344 | Kubernetes (traffic mirroring) | yes | kube credentials; operator license for teams | A [UNVERIFIED] | Agent pod tunnels traffic through the kube API port-forward |
| 39 | azcopy | 104,179 | Azure Storage | yes | OAuth bearer with refresh, SAS in URL, or Shared Key signing | B | SAS tokens are credentials inside URLs |
| 40 | hf | 102,581 | Hugging Face Hub | yes | bearer | A | Large downloads via CDN redirects |
| 41 | opentofu | 99,601 | Every cloud provider | yes | provider credentials | B |  |
| 42 | mysql-client | 96,574 | MySQL servers | yes | DB protocol | B |  |
| 43 | getsentry/tools/sentry-cli 58,819 + sentry-cli (cask) 12,277 + homebrew/cask/sentry-cli 15,750 | 86,846 | Sentry | yes | bearer | A | Mostly CI |
| 44 | antigravity-cli (cask) | 85,972 | Google Antigravity | yes | OAuth with refresh [UNVERIFIED] | A+resign (mint) |  |
| 45 | jfrog-cli | 82,562 | JFrog Artifactory / Xray | yes | bearer (access token) or Basic | A |  |
| 46 | steipete/tap/goplaces | 82,394 | Google Places API | no (community) | custom header API key [UNVERIFIED] | A |  |
| 47 | aws-sam-cli | 78,775 | AWS (Lambda, CloudFormation) | yes | SigV4 signing | B | Also builds/uploads to S3; local Docker emulation |
| 48 | steipete/tap/sag | 78,770 | ElevenLabs text-to-speech | no (community) | custom header `xi-api-key` | A | Audio plays locally |
| 49 | mongosh | 75,061 | MongoDB / Atlas | yes | DB protocol (SCRAM, X.509, OIDC) | B | Interactive REPL; B needs PTY streaming |
| 50 | steipete/tap/wacli | 73,211 | WhatsApp (Web multi-device protocol) | no (community) | device session keys over WebSocket (Noise) [UNVERIFIED] | B | Unofficial; state must live with the keys |
| 51 | qwen-code | 72,122 | Alibaba Qwen | yes | OAuth with refresh, or API key | A+resign / A |  |
| 52 | railway | 70,323 | Railway | yes | bearer | A |  |
| 53 | azure/kubelogin/kubelogin | 68,822 | Azure AKS (Kubernetes auth) | yes | OAuth with refresh (Entra bearer) | A+resign (mint) | kubectl exec plugin; return placeholder, proxy injects real token |
| 54 | databricks/tap/databricks | 63,794 | Databricks | yes | bearer (PAT) or OAuth with refresh | A | PAT is simplest |
| 55 | pulumi 40,239 + pulumi/tap/pulumi 22,799 | 63,038 | Pulumi Cloud + every cloud provider | yes | bearer (`Authorization: token`) + provider credentials | B | Providers need AWS/GCP/Azure credentials |
| 56 | mosh | 62,311 | Remote hosts | yes | SSH bootstrap, then UDP | out of scope |  |
| 57 | pi-coding-agent | 61,430 | Many LLM providers | no (third-party agent) | API keys or subscription OAuth | A / A+resign |  |
| 58 | summarize | 60,923 | LLM providers | no (third-party) | per provider API key | A |  |
| 59 | hashicorp/tap/vault | 60,468 | HashiCorp Vault | yes | custom header `X-Vault-Token` | A | Output is secrets; policy matters more than transport |
| 60 | firebase-cli | 58,810 | Firebase / Google | yes | OAuth with refresh (Google bearer) | A+resign (mint) / B |  |
| 61 | homebrew/cask/vercel | 55,617 | Vercel | yes | bearer (OAuth device flow) | A | `vercel env pull` writes secrets locally |
| 62 | cosign | 55,156 | OCI registries + Sigstore | yes | registry Basic → bearer; OIDC for keyless signing | A / unclear (keyless OIDC) | Keyless signing opens a browser OIDC flow |
| 63 | openssh | 53,079 | Remote hosts | yes | SSH | B / out of scope | Transport for git, rsync, ansible |
| 64 | temporal | 52,354 | Temporal Cloud | yes | bearer API key over gRPC, or mTLS | A (gRPC through proxy) [UNVERIFIED] / B | Also runs a local dev server, which needs no credential |
| 65 | bitwarden-cli | 50,464 | Bitwarden | yes | OAuth bearer + client-side decryption with master password | B |  |
| 66 | doctl | 50,186 | DigitalOcean | yes | bearer | A | Simple |
| 67 | openshift-cli | 47,356 | Red Hat OpenShift | yes | bearer (OAuth access token, expires) or client certificate | A | Same shape as kubectl |
| 68 | dopplerhq/cli/doppler 32,363 + dopplerhq/cli/doppler (cask) 14,010 | 46,373 | Doppler | yes | bearer / Basic (service token) | A | `doppler run` injects secrets into local processes |
| 69 | sonar-scanner | 46,191 | SonarQube / SonarCloud | yes | bearer token | A | Mostly CI |
| 70 | oci-cli | 44,535 | Oracle Cloud | yes | HTTP Signatures (RSA over headers) | A+resign | Proxy must sign each request with the user's key |
| 71 | steipete/tap/ordercli | 43,301 | Foodora / Deliveroo | no (community) | session token [UNVERIFIED] | unclear |  |
| 72 | atlassian/acli/acli | 42,395 | Atlassian Jira (Confluence read-only at best; org admin) | yes | Basic (email:API token) or OAuth | A |  |
| 73 | snyk/tap/snyk 24,949 + snyk-cli 17,292 | 42,241 | Snyk | yes | `Authorization: token` or OAuth with refresh | A / A+resign |  |
| 74 | wrangler | 41,113 | Cloudflare | yes | bearer (API token) or OAuth with refresh | A | Use an API token to avoid refresh |
| 75 | skopeo | 40,952 | OCI registries | yes | Basic → bearer token exchange | A |  |
| 76 | mongodb-atlas-cli | 40,344 | MongoDB Atlas | yes | OAuth with refresh (bearer) or API keys with HTTP Digest | A+resign | Digest needs per-request computation |
| 77 | helmfile | 40,343 | Kubernetes + chart registries | no (community) | kube + registry credentials | A | Wraps helm |
| 78 | block-goose-cli | 35,156 | Many LLM providers | no (Block's agent) | per provider | A |  |
| 79 | sqlcmd | 33,818 | SQL Server / Azure SQL | yes | DB protocol (TDS; SQL auth or Entra token) | B | go-sqlcmd |
| 80 | heroku/brew/heroku 20,223 + heroku 13,554 | 33,777 | Heroku | yes | bearer (from `.netrc`) | A (API) / B (`heroku run`) | git push uses Basic |
| 81 | crane | 32,514 | OCI registries | yes | Basic → bearer token exchange | A | Google go-containerregistry |
| 82 | signadot/tap/signadot-cli | 31,966 | Signadot | yes | custom API-key header [UNVERIFIED] | A |  |
| 83 | cycode | 30,563 | Cycode | yes | client id/secret exchanged for a JWT | A+resign (mint) |  |
| 84 | mycli | 30,265 | MySQL servers | no (community) | DB protocol | B |  |
| 85 | anthropics/tap/ant (cask) | 30,031 | Anthropic API | yes | custom header `x-api-key` | A |  |
| 86 | withgraphite/tap/graphite | 29,299 | Graphite (stacked PRs on GitHub) | yes | bearer-style token [UNVERIFIED header] | A | `gt` also pushes with the local git credential |
| 87 | stern | 28,434 | Kubernetes logs | no (community) | kube credentials | A | Streams logs |
| 88 | aws-cdk | 28,192 | AWS (CloudFormation) | yes | SigV4 signing | B | Node; synth is local, deploy needs AWS |
| 89 | circleci | 27,629 | CircleCI | yes | custom header `Circle-Token` | A |  |
| 90 | kiro-cli (cask) | 25,835 | Kiro (AWS) | yes | OAuth with refresh (Builder ID / IAM Identity Center) [UNVERIFIED] | A+resign (mint) |  |
| 91 | hashicorp/tap/packer | 25,419 | Cloud image builders | yes | provider credentials + SSH to build VMs | B |  |
| 92 | restic | 24,754 | Backup repos on S3/B2/SFTP/etc. | no (community) | backend credentials + repository password (client-side encryption) | B |  |
| 93 | openclaw-cli | 24,158 | Personal assistant gateway (LLMs + chat apps) | no | many: LLM keys, chat-app sessions | unclear / B | Long-running daemon holding many credentials |
| 94 | eksctl | 23,873 | AWS EKS | yes | SigV4 + presigned STS token for Kubernetes | B | Writes kubeconfig that calls `aws eks get-token` |
| 95 | istioctl | 23,088 | Kubernetes (Istio) | yes | kube credentials | A | Inherits kubeconfig |
| 96 | cloud-sql-proxy | 22,907 | Google Cloud SQL | yes | OAuth bearer to the Admin API + ephemeral client certs (mTLS) to the database | unclear | A local tunnel by design; running it remotely does not give a local socket |
| 97 | kubeseal | 22,777 | Kubernetes (Sealed Secrets) | yes | kube credentials | A | Fetches the controller cert |
| 98 | renovate | 22,539 | GitHub/GitLab/etc. (dependency bot) | yes (Mend) | bearer (platform token) | A | Mostly CI |
| 99 | datadog-labs/pack/pup | 22,342 | Datadog | yes | custom headers `DD-API-KEY` + `DD-APPLICATION-KEY`, or OAuth | A |  |
| 100 | hcloud | 22,260 | Hetzner Cloud | yes | bearer | A | Simple |
| 101 | llm | 21,989 | Many LLM providers | no (community) | per provider API key | A |  |
| 102 | cursor-cli (cask) | 21,519 | Cursor | yes | bearer session token / API key [UNVERIFIED] | A [UNVERIFIED] |  |
| 103 | talosctl | 20,838 | Talos Linux nodes | yes | mTLS over gRPC | B | Talos API is gRPC with client certs; Talos is in the official tap too |
| 104 | asc | 20,534 | App Store Connect | no (community) | JWT (ES256) signed locally from .p8 key | A+resign |  |
| 105 | fabric-ai | 20,381 | Many LLM providers | no (community) | per provider API key | A |  |
| 106 | azure/functions/azure-functions-core-tools@4 | 20,012 | Azure Functions | yes | OAuth bearer (via az) | B | Depends on az login |
| 107 | percona-toolkit | 19,363 | MySQL / MariaDB servers | yes | DB protocol | B |  |
| 108 | mongodb/brew/mongodb-database-tools | 19,291 | MongoDB (dump/restore/import) | yes | DB protocol | B |  |
| 109 | clickhouse (cask) | 19,114 | ClickHouse / ClickHouse Cloud | yes | native protocol; HTTP Basic on the HTTP interface | B | Cask ships server+client binary |
| 110 | googleworkspace-cli | 18,797 | Google Workspace (Drive, Gmail, Calendar, Sheets, …) | no (`gws`; in Google's GitHub org but labelled community, not an officially supported Google product) | OAuth with refresh (Google bearer) | A+resign (mint) |  |
| 111 | aws-iam-authenticator | 18,707 | AWS EKS (Kubernetes auth) | yes | presigned STS URL used as bearer | A+resign (mint) | Server can mint the token kubectl needs; output is itself a credential |
| 112 | neonctl | 18,565 | Neon | yes | bearer (API key) or OAuth with refresh | A |  |
| 113 | flyway | 18,298 | Any SQL database (migrations) | yes | DB protocol | B | Redgate account optional |
| 114 | hermes-agent | 17,760 | Many LLM providers + chat channels | no (Nous Research) | per provider [UNVERIFIED] | A / unclear |  |
| 115 | kubelogin | 17,682 | OIDC login for Kubernetes (int128) | no (community) | OAuth/OIDC with refresh | A+resign (mint) | exec plugin; IdP refresh token must stay on the server |
| 116 | infisical/get-cli/infisical | 17,049 | Infisical | yes | bearer (machine identity access token) | A |  |
| 117 | checkmarx/ast-cli/ast-cli | 16,785 | Checkmarx One | yes | OAuth client credentials or API key (refresh token) | A+resign (mint) |  |
| 118 | velero | 16,762 | Kubernetes backups | yes | kube credentials (object-store creds live in-cluster) | A |  |
| 119 | skaffold | 16,755 | Kubernetes + image registries | yes | kube + registry credentials | A | Builds locally with Docker |
| 120 | lftp | 16,408 | FTP/SFTP servers | no (community) | FTP/SSH login | B |  |
| 121 | ipatool | 15,762 | Apple App Store (Apple ID) | no (community) | Apple ID session cookies [UNVERIFIED] | unclear | Private Apple endpoints |
| 122 | aliyun-cli | 15,680 | Alibaba Cloud | yes | HMAC signing (ACS3 / RPC signature) | A+resign | Same class as SigV4 |
| 123 | shopify/shopify/shopify-cli | 15,664 | Shopify (apps and themes) | yes | OAuth with refresh (Shopify identity) | A+resign (mint) | Development CLI, not store admin |
| 124 | cilium-cli | 15,457 | Kubernetes (Cilium) | yes | kube credentials | A |  |
| 125 | mistral-vibe | 15,238 | Mistral | yes | bearer API key | A |  |
| 126 | steipete/tap/bird | 14,930 | X (Twitter) web GraphQL | no (community) | browser cookies + CSRF header [UNVERIFIED] | A | Unofficial API; account risk |
| 127 | pgcli | 14,911 | PostgreSQL servers | no (community) | DB protocol | B |  |
| 128 | microsoft/mssql-release/mssql-tools18 | 13,929 | SQL Server | yes | DB protocol (TDS) | B | Legacy sqlcmd/bcp |
| 129 | render | 13,283 | Render | yes | bearer | A |  |
| 130 | logcli | 12,629 | Grafana Loki | yes | Basic, bearer or mTLS | A |  |
| 131 | autossh | 12,508 | Remote hosts | no | SSH | B / out of scope |  |
| 132 | ghr | 12,375 | GitHub Releases | no | bearer | A | Uploader; mostly CI |
| 133 | signal-cli | 12,088 | Signal | no (community) | Signal protocol device keys | B | Keys and message state must live together |
| 134 | mysql-client@8.4 | 11,943 | MySQL servers | yes | DB protocol | B |  |
| 135 | argo | 11,849 | Argo Workflows | yes | bearer or kube credentials | A |  |
| 136 | kimi-code | 11,756 | Moonshot Kimi | yes | bearer API key or OAuth [UNVERIFIED] | A |  |
| 137 | infracost | 11,601 | Infracost | yes | custom header `X-Api-Key` | A |  |
| 138 | teleport | 11,350 | Teleport | yes | short-lived SSH and X.509 certs from SSO (mTLS) | B |  |
| 139 | tea | 11,161 | Gitea / Forgejo | yes | bearer (`Authorization: token`) | A | Self-hosted hosts |
| 140 | livekit-cli | 10,853 | LiveKit Cloud | yes | JWT signed locally with API secret | A+resign | Proxy must mint JWTs |
| 141 | golang-migrate | 10,651 | Any SQL database (migrations) | no (community) | DB protocol | B |  |
| 142 | kcat | 10,459 | Kafka clusters (Confluent etc.) | no (community) | Kafka protocol (SASL/PLAIN, SCRAM, mTLS) | B |  |
| 143 | grok-build (cask) | 10,182 | xAI | yes | bearer API key / account login [UNVERIFIED] | A |  |

Notes on the table:

- The Azure CLI appears as the formula alias `homebrew/cask/azure-cli` (302,542) and the cask `azure-cli` (102,417); the two are added together.
- `postgresql@14`–`@18`, `mysql`, `mariadb` and `redis` also contain the client (psql, mysql, redis-cli) but are mainly installed to run a local server, so they are in the borderline list. `libpq` and `mysql-client` are the client-only installs.
- Claude Code also ships as the desktop cask `claude` (268,164), and Codex as `codex-app` (49,304); these are apps and are not counted.

### 1.4 Borderline

| Homebrew name | Installs (365d) | Why borderline |
|---|---|---|
| node (npm) | 2,599,517 | npm needs a token only to publish or to read private packages. Same for `pnpm` (620,507), `yarn` (61,491), `bun` (182,586 across two names) |
| uv | 2,109,939 | Registry token only for publishing or private indexes. Same for `poetry` (95,157), `composer` (153,050), `maven` (305,784), `gradle` (197,352), `nuget` (18,247), `rust` / cargo (331,924), `cocoapods` (341,070, trunk session) |
| docker | 736,229 | Mainly a client for a local daemon; registry login (Docker Hub, ECR, GHCR) is needed only to push or for private images. Also `docker-compose` (364,277), `docker-buildx` (114,178), `podman` (200,020) |
| ollama | 684,343 | Local models need nothing; ollama.com sign-in is needed for cloud models and `push`, and requests are signed with a local ed25519 key |
| yt-dlp | 644,754 | Works without login; browser cookies are passed for members-only or age-gated content. Same for `gallery-dl` (35,843), `streamlink` (14,247) |
| postgresql@14–@18 | 729,091 (five versions) | Server plus psql; mostly local servers |
| redis | 339,000 | Server plus redis-cli; mostly local. `valkey` (14,551) the same |
| git-credential-manager (cask) | 328,069 | A credential store itself (OAuth for GitHub, Azure Repos, Bitbucket). Lyrebird would replace it, not wrap it |
| microsoft/git/microsoft-git (cask) | 270,360 | Microsoft's git fork for very large repos (Azure Repos); same transport as git |
| mysql, mysql@8.0, mysql@8.4, mariadb | 376,203 | Server plus client; mostly local servers |
| tailscale | 154,239 | The credential is a WireGuard machine key and a Noise-protocol session to the control plane, not an API token. Also `netbirdio/tap/netbird` (14,778), `openvpn` (47,033), `openconnect` (13,960), `wireguard-tools` (35,053), `sing-box` (17,949), `cloudflare-warp` (cask, 20,526) |
| rsync | 142,610 | Remote use is over SSH (see openssh). Also `putty` (22,857), `sshuttle` (26,613), `ssh-copy-id` (10,399) |
| mas | 120,070 | Uses the Mac App Store session already signed in on the Mac |
| xcodes | 137,142 (two names) | Apple ID sign-in only to download Xcode from Apple |
| sops | 99,876 | Decrypts with a cloud KMS (AWS/GCP/Azure credentials) or a local age/PGP key |
| semgrep | 78,531 | Scans offline; login only for the Semgrep AppSec Platform |
| k6 | 68,501 | Local load tests need nothing; Grafana Cloud token for cloud runs |
| subversion | 68,187 | Transport like git (Basic over HTTPS, or SSH). `mercurial` (15,410) the same |
| duckdb | 63,712 | Local by default; MotherDuck token for the hosted service |
| trufflehog | 63,399 | No account of its own; "verification" calls services with the secrets it finds |
| bufbuild/buf/buf + buf | 61,251 | Lint/build is local; Buf Schema Registry token for push and private modules |
| mongodb/brew/mongodb-community | 52,271 | A server |
| cliproxyapi | 49,290 | Itself a credential-holding proxy that turns Claude/Codex/Gemini subscription logins into an API. A competitor-shaped tool, not a client |
| multica-ai/tap/multica | 47,352 | CLI for the Multica agent task board; needs a login to a Multica server [UNVERIFIED] |
| aws-vault | 44,604 | A local AWS credential store; Lyrebird replaces its purpose |
| docker-credential-helper, docker-credential-helper-ecr | 76,865 | Credential stores for docker; replaced, not wrapped |
| certbot | 38,938 | ACME account is local; DNS plugins need DNS-provider API tokens |
| docker/tap/sbx (cask) | 38,159 | Docker's agent sandboxes; Docker login [UNVERIFIED] |
| tuist (cask) | 28,738 | Local project generator; Tuist cloud account optional |
| gitlab-runner | 28,654 | A long-running CI agent with a runner token, not a CLI people type |
| goreleaser, danger/tap/danger-swift | 47,415 | Need a GitHub token, but run in CI |
| grafana-alloy | 27,785 | A telemetry agent with remote-write credentials, not an interactive CLI |
| kafka | 18,161 | Server plus CLI scripts that take SASL credentials (kcat is kept) |
| dolt | 16,791 | Local database; DoltHub login only for remotes |
| asciinema | 15,127 | Upload to asciinema.org uses an install token |
| defenseunicorns/tap/uds | 12,975 | Kubernetes bundle tool; uses kubeconfig and registries |
| localstack/tap/localstack-cli | 11,990 | Emulator is local; the auth token only unlocks the paid edition |
| frontasticgmbh/tap/frontastic-cli | 11,781 | commercetools Frontend developer CLI [UNVERIFIED what it authenticates] |
| step | 10,791 | smallstep CA client; credential is a provisioner password or OIDC login to the user's own CA |
| github-mcp-server | 10,686 | Needs a GitHub token, but it is an MCP server, not a CLI people type |
| postmanlabs/postman-insights-agent/postman-insights-agent | 10,429 | Traffic agent with a Postman API key |
| systeminit/tap/swamp | 10,244 | System Initiative's infra automation CLI [UNVERIFIED auth] |
| neo4j | 10,084 | Server (cypher-shell included) |
| freetds | 70,306 | Mostly a library; `tsql` client included |

Excluded although they hold a credential: `gnupg`, `age`, `git-crypt`, `ykman`, `pinentry-mac`, `openhue-cli` (local Hue bridge key), `steipete/tap/imsg` and `remindctl` (local Apple data), `obsidian-cli`, `camsnap` (local cameras), `peekaboo` (screen capture; optional AI keys), `codexbar`, `ccusage`.

Desktop apps that point at Part 2 (excluded from Part 1 because they are GUI apps, but they show which services people use daily on the same machines): Discord 116,601, Spotify 112,634, Slack 92,766, WhatsApp 85,812, Notion 71,817, Zoom 64,615, Telegram 55,238 (+12,413 telegram-desktop), Microsoft Teams 47,245, Figma 46,404, Google Drive 45,716, WeChat 20,923, OneDrive 19,860, Dropbox 18,745, Microsoft Outlook 14,882, Linear 10,375.

---

## Part 2. Popular services with no adequate official CLI

### 2.1 Question and method

Lyrebird's promise is "the official CLI, unchanged". For services that have no official CLI, or only one for building apps on the platform, there is nothing to wrap. Lyrebird could ship its own first-party CLI for these. This part finds the most popular such services.

Each service was checked for:

- an official CLI, and how much of the service's normal API it covers;
- the most popular community CLI, with its GitHub stars as a demand signal;
- the API's auth type;
- evidence of popularity.

Star counts were read from the GitHub API on 2026-12-04.

### 2.2 The main finding: most of the gaps closed in 2026

Many vendors shipped agent-oriented CLIs this year:

- Notion `ntn` (2026-05)
- HubSpot Agent CLI (public beta 2026-06)
- Asana `asana-cli` (about 2026-11)
- Intercom `@intercom/cli`
- Airtable `@airtable/mcp-cli`
- Todoist `td`
- Google `gwscli` (GA 2026-11-24)
- Lark `lark-cli`, DingTalk and WeCom CLIs

The popular services still **without** a general-use official CLI are:

- Slack
- Microsoft 365 (Microsoft retired its Graph CLI, `mgc`, on 2026-08-28)
- Linear
- Zendesk
- ClickUp
- Mailchimp
- monday.com
- Trello
- Calendly
- Figma (for its REST API)
- Discord, Telegram and WhatsApp (for their business and bot APIs)
- LinkedIn, Reddit, YouTube and Spotify

Confluence is only partly covered by Atlassian's `acli`.

### 2.3 Popularity evidence

- **Zapier, "popular apps"**, in order: Google Sheets, Gmail, Slack, Google Calendar, Google Drive, Facebook Lead Ads, HubSpot, Google Forms, Notion, Mailchimp, Stripe, LeadConnector, Outlook, Calendly, Typeform, Airtable, Trello, Salesforce, Google Docs, Jotform, Gravity Forms, monday.com. ([zapier.com/apps](https://zapier.com/apps))
- **Composio toolkits**, sorted by popularity (2,126 toolkits in all). The top 30 include:
  - Gmail, Google Calendar, Google Drive, Outlook (#4), Twitter (#5)
  - Sheets, Notion, Slack, Airtable, HubSpot
  - Gong, Asana, Pipedrive, Linear (#20), Teams (#22)
  - Salesforce, Jira, Instagram

  ([composio.dev/toolkits](https://composio.dev/toolkits))
- **Make, "apps teams connect most"**: Salesforce, ServiceNow, Zendesk, HubSpot, Microsoft Teams, Slack, NetSuite, OpenAI, BambooHR, Sage Intacct. ([make.com/en/integrations](https://www.make.com/en/integrations))
- **Pipedream catalog order** (not explicitly labelled as popularity): Notion, Google Sheets, Slack, Linear, Gmail, Google Drive, Google Calendar, Supabase, and further down Zendesk, Teams, Salesforce, HubSpot. ([pipedream.com/apps](https://pipedream.com/apps))
- **PulseMCP, estimated weekly visitors for MCP servers.** The list is sorted by "recommended", so it is not a strict ranking: Notion (official) 262k, Linear (official) 233k, Stripe 228k, Figma (official) 207k, Slack about 135k. ([pulsemcp.com/servers](https://www.pulsemcp.com/servers))
- **Smithery front page** (no counts shown): Zoom, Slack, Gmail, Google Calendar, Notion, Linear, Jira, Salesforce, HubSpot, Google Drive, Outlook Mail. ([smithery.ai](https://smithery.ai))
- **heliohq/anycli** has 141 tool definitions:
  - It includes attio, calendly, discord, figma, gmail, google-calendar, google-drive, google-sheets, google-docs, hubspot, intercom, klaviyo, lark, linkedin, mailchimp, microsoft-outlook, microsoft-calendar, microsoft-onedrive, notion, pipedrive, quickbooks, reddit, salesforce, shopify, slack, x, xero, youtube and zoho-crm.
  - It has **no** definitions for linear, jira, confluence, asana, trello, clickup, monday, dropbox, todoist, teams or whatsapp.
- **GitHub stars of CLIs (demand signal):**
  - googleworkspace/cli (`gws`) 32.6k, larksuite/cli 18.3k, ankitpokhrel/jira-cli 6.1k, sferik/x-cli 5.6k
  - DingTalk workspace CLI 4.2k, insanum/gcalcli 3.8k, WecomTeam/wecom-cli 3.4k, openclaw/wacli 3.0k
  - rusq/slackdump 2.9k, sachaos/todoist 1.7k, pnp/cli-microsoft365 1.5k, schpet/linear-cli 1.1k
- **Homebrew (Part 1):**
  - Community Workspace CLIs have high install counts: gogcli has 239k installs across three names and `gws` has 19k.
  - People install personal-messaging CLIs even though they use unofficial protocols: wacli (WhatsApp) has 73k installs and bird (X, using browser cookies) has 15k.
  - Desktop casks show daily use of Discord (117k), Spotify (113k), Slack (93k), WhatsApp (86k), Notion (72k), Zoom (65k), Telegram (68k), Teams (47k), Figma (46k) and Linear (10k).

### 2.4 Per-service table

| Service | Official CLI and what it covers | Top community CLI (stars) | API auth | Tier |
|---|---|---|---|---|
| Slack | `slack` (slackapi/slack-cli, 324★) is for building Slack apps. Since v4.1 it has `slack api <method>`, but only with an installed app's token from inside an app project [token handling UNVERIFIED] | slack-term 6.6k (TUI); slackdump 2.9k (export); rockymadden/slack-cli 1.1k (dead since 2023) | Bot and user OAuth tokens (long-lived unless rotation is on) | **Wave 1** |
| Microsoft 365 (Outlook mail, calendar, OneDrive, Teams) | **None.** The Microsoft Graph CLI (`mgc`) was retired on 2026-08-28; Microsoft points to Graph PowerShell. `m365` (pnp/cli-microsoft365, 1.5k★) is PnP community work sponsored by Microsoft but not a Microsoft product; it leans toward SharePoint and tenant admin | m365 1.5k; tiny outlook/teams CLIs | Entra ID OAuth with refresh | **Wave 1** |
| Linear | **None.** linear/linear-release (75★) only tracks releases. Linear offers a hosted MCP server, a GraphQL API and an SDK | schpet/linear-cli 1.1k (v4.0.0, 2026-11-30) | Personal API key (`Authorization: <key>`) or OAuth 2 | **Wave 1** (or adopt schpet/linear-cli) |
| Zendesk | `zcli` (80★) handles apps, themes and connectors only; it does not cover tickets or users | none notable | API token (`email/token:` Basic) or OAuth | **Wave 1** |
| ClickUp | **None.** A PyPI package says "There's no official ClickUp CLI", and an open feedback request asks for one | krodak/clickup-cli 135; several others | Personal token or OAuth | **Wave 1** |
| Mailchimp | None | nothing maintained | API key (Basic, any user) or OAuth | **Wave 1** |
| monday.com | `mapps` (12★) is for app development only. An `mcli` appears in monday's developer docs, but who maintains it is unclear [UNVERIFIED]. Official MCP server exists | none notable | API token (long-lived) or OAuth | Wave 2 (wave 1 if `mcli` turns out not to be official) |
| Confluence | `acli`'s official reference lists only admin, jira and rovodev. Third-party docs show `acli confluence space list` and `page view`, so it is probably read-only [partly UNVERIFIED] | pchuri/confluence-cli 331 | API token (Basic) or OAuth 3LO | Wave 2 |
| Trello | None; `acli` has no Trello commands | mheap/trello-cli 349 | API key + token (long-lived) | Wave 2 |
| Calendly | None | none notable | PAT or OAuth with refresh | Wave 2 |
| Figma | Only the Code Connect CLI (`figma connect`); official MCP server | silships/figma-cli 1.2k (drives the desktop app over CDP, not REST) | PAT (expires) or OAuth 2 | Wave 2 |
| Discord | None | nothing maintained | Bot token (`Authorization: Bot …`) | Wave 2 |
| Telegram (Bot API) | None | vysheng/tg 7.3k (user client, dead) | Bot token in the URL path | Wave 2 |
| WhatsApp (Cloud API) | None | openclaw/wacli 3.0k (personal account, unofficial protocol; 73k brew installs) | System-user token (long-lived) | Wave 2. Business API only; personal-account automation is unofficial |
| YouTube Data API | None; `gwscli` does not cover it | yt-dlp 213k (downloads, not the API) | Google OAuth with refresh | Wave 2 |
| Spotify | None for the Web API | spotify-tui 19.5k (dead); spotify-player 7.3k (player) | OAuth with refresh | Wave 2 |
| Reddit | None | nothing API-based | OAuth; new apps need approval [UNVERIFIED] | Wave 2 |
| LinkedIn | None | none | 3-legged OAuth, 60-day tokens; refresh only for approved partners | Wave 2 (API heavily restricted) |
| Zoom, Pipedrive, QuickBooks, Xero, Klaviyo | None | none notable | OAuth (QuickBooks and Xero with refresh); Pipedrive and Klaviyo API keys | Wave 2. All five appear in Composio's top lists, Smithery or anycli |
| Notion | `ntn`, launched 2026-05-13. Covers the whole public API (`ntn api`), Markdown helpers for pages, and Workers deploy. Beta at launch; changelog now shows 0.23.x | kris-hansen/notion-cli 130 | Integration token or OAuth | Skip: official CLI is adequate |
| Google Workspace (Gmail, Calendar, Drive, Sheets, Docs) | **`gwscli`**, official, GA 2026-11-24, works through Google's Workspace MCP servers. `gws` (googleworkspace/cli, 32.6k★, Homebrew `googleworkspace-cli`) sits in Google's GitHub org but says it is a community project, "not an officially supported Google product"; Google suggests moving to `gwscli`. Reported but not confirmed: from 2027-02-01, agents must use Google's MCP servers or the official CLI [UNVERIFIED] | gws 32.6k; gogcli (brew 239k); gcalcli 3.8k | OAuth 2 with refresh | Skip: official exists. Support `gwscli` (and `gws`/gogcli) through A+resign (mint) |
| Jira | `acli` covers work items (create, search, edit, transition, assign, comment), boards, sprints, projects and filters | ankitpokhrel/jira-cli 6.1k | API token (Basic) or OAuth 3LO | Skip: `acli` is adequate |
| Salesforce | `sf`, GA, full coverage including `sf data` and `sf api request` | – | OAuth with refresh | Skip |
| HubSpot | `hs` is for CMS and developer projects. The separate **HubSpot Agent CLI** (public beta since 2026-06-23) covers CRM records and HubSQL queries | – | Private-app token or OAuth with refresh | Skip for now; recheck when it leaves beta |
| Airtable | `@airtable/mcp-cli`, "the official Airtable CLI" (v0.2, 41★); commands are generated from the MCP server | – | PAT | Skip for now; thin and new |
| Intercom | `@intercom/cli`, official: contacts, conversations, help center, plus raw `intercom api` | – | Access token or OAuth | Skip |
| Asana | `asana-cli` (`@asana-api/cli`), official, about 2026-11 | timwehrle/asana 23 | PAT or OAuth with refresh | Skip |
| Todoist | `td` (todoist/todoist-cli, 342★), official | sachaos/todoist 1.7k | API token or OAuth | Skip |
| Dropbox | `dbxcli` (dropbox org, 1.2k★, active): files, shared links, team | – | OAuth, short-lived tokens with refresh | Skip |
| X / Twitter | `xurl` (xdevplatform, 1.4k★), official, curl-style, full API (115k Homebrew installs) | sferik/x-cli 5.6k | OAuth 2 PKCE with refresh, OAuth 1.0a, app bearer | Skip |
| Shopify | Shopify CLI. Mainly app, theme and Hydrogen development, but `shopify store auth` and `store execute` run Admin GraphQL on a store | – | Store access token or OAuth | Skip |
| Feishu / Lark | `lark-cli` (larksuite/cli, 18.3k★), official, 200+ commands, as user or bot | – | App credentials + user OAuth device flow | Skip |
| DingTalk | dingtalk-workspace-cli (4.2k★), says it is officially open-sourced | – | App key/secret + user OAuth | Skip |
| WeCom (WeChat Work) | WecomTeam/wecom-cli (3.4k★), describes itself as the WeCom Open Platform CLI [ownership UNVERIFIED] | – | Corp ID/secret + user auth | Skip |
| Stripe | stripe/stripe-cli, official | – | API key | Skip |

### 2.5 Recommendation

**Wave 1** (in this order):

1. **Slack.** It is the most-connected app after Google on Zapier, Composio and Make, and the desktop app is installed on the same machines (93k Homebrew installs). The official CLI does not cover reading channels or posting as a user, which is most of what agents do. Bot and user tokens are long-lived bearer tokens, so this is plain Route A.
2. **Microsoft 365 (Outlook mail and calendar, OneDrive, Teams).** Microsoft retired `mgc`, so nothing official is left except PowerShell. Outlook is #4 and Teams #22 on Composio. Microsoft 365 is the business counterpart to Google Workspace, which now has an official CLI. The credential is Entra OAuth with refresh, which is exactly the kind of credential that should not sit on an agent machine. Needs A+resign (mint). It is also the largest API surface on this list, so start with mail, calendar and files.
3. **Linear.** It has no CLI, its official MCP server draws about 233k weekly visitors on PulseMCP, and its users are developers, Lyrebird's core audience. The API key is a plain header. Option: package schpet/linear-cli (1.1k★, actively released) instead of writing one.
4. **Zendesk.** It is on Make's top list and in Pipedream's catalog. `zcli` covers only app and theme work, not tickets.
5. **ClickUp.** It has no official CLI and users have asked for one in public. Simple token auth.
6. **Mailchimp.** #10 on Zapier, no CLI of any kind. Simple API key.

Why these and not others: each one is high on at least two of the popularity lists, has no general-use official CLI, and uses a token or OAuth credential that Lyrebird's proxy can hold. Wave 1 also includes the Atlassian and Microsoft gaps that Helio's anycli does not cover (it has no Linear, Teams or ClickUp definitions).

**Wave 2:**

- Confluence, monday.com, Trello, Calendly, Figma (REST)
- Discord, Telegram and WhatsApp Cloud (bot APIs)
- YouTube, Spotify, Reddit, LinkedIn
- Zoom, Pipedrive, QuickBooks, Xero, Klaviyo

Recheck monday.com and Confluence first, because their official status is unclear.

**Skip for first-party work, but support the official CLI through the proxy:**

- Notion `ntn`, Google `gwscli`, Atlassian `acli` (Jira), Salesforce `sf`, Intercom, Asana, Todoist, Dropbox `dbxcli`, X `xurl`, Shopify, Lark, DingTalk, WeCom, Stripe.
- HubSpot's Agent CLI (beta) and Airtable's CLI are new enough to recheck in a few months.

**Design notes from this part:**

- **A first-party CLI is not wrapping an official one.** For a first-party CLI, Lyrebird owns the command surface, so "identical to the official tool" does not apply. The CLI can be written to call through the proxy with a placeholder from the start, so it needs no CA trust work.
- **Mint support is needed for many official CLIs.** Many of the official CLIs that now exist (gwscli, Salesforce `sf`, Dropbox, HubSpot) use OAuth with refresh. A+resign (mint) is needed to support them, not only first-party tools.
- **Some community CLIs use personal-account protocols.** wacli (WhatsApp Web), bird (X cookies) and signal-cli use unofficial protocols and device keys. They only fit Route B, and they carry account-ban risk. Lyrebird should not ship first-party versions of these.

### 2.6 Sources

- Notion:
  - [ntn announcement](https://x.com/NotionHQ/status/2054625030970220834)
  - [coverage](https://bitroot.org/blog/2026-05-14-notion-releases-ntn-cli-for-terminal-api-access/)
  - [makenotion/skills notion-cli](https://github.com/makenotion/skills/blob/main/skills/notion-cli/SKILL.md)
  - [changelog](https://developers.notion.com/page/changelog)
  - [CLI docs](https://developers.notion.com/cli/get-started/overview)
- Google Workspace:
  - [gwscli release notes](https://developers.google.com/workspace/cli/release-notes)
  - [gwscli guide](https://developers.google.com/workspace/guides/workspace-cli)
  - [gws README](https://github.com/googleworkspace/cli/blob/main/README.md)
- Linear:
  - [schpet/linear-cli](https://github.com/schpet/linear-cli)
  - [article on the missing CLI](https://dev.to/radial/the-linear-cli-linear-never-shipped-driving-your-tracker-from-the-terminal-29mb)
- Slack: [`slack api` command](https://dev.classmethod.jp/en/articles/slack-cli-slack-api/)
- Atlassian:
  - [acli command reference](https://developer.atlassian.com/cloud/acli/reference/commands/)
  - [Confluence support thread](https://community.atlassian.com/forums/Rovo-questions/acli-confluence-support/qaq-p/3158218)
- HubSpot: [Agent CLI beta](https://developers.hubspot.com/changelog/hubspot-agent-cli-available-in-public-beta)
- Asana: [Asana CLI](https://developers.asana.com/docs/asana-cli)
- Intercom: [@intercom/cli](https://www.npmjs.com/package/@intercom/cli)
- Airtable: [Airtable CLI](https://airtable.com/developers/agents/mcp/cli)
- Todoist: [Todoist CLI](https://www.todoist.com/cli)
- X: [xurl](https://docs.x.com/tools/xurl)
- Microsoft: [Graph CLI retirement](https://devblogs.microsoft.com/microsoft365dev/microsoft-graph-cli-retirement/)
- Shopify: [store execute](https://shopify.dev/docs/api/shopify-cli/store/store-execute)
- Zendesk: [zcli](https://github.com/zendesk/zcli)
- ClickUp: [clickup-cli on PyPI](https://pypi.org/project/clickup-cli/1.7.0/)
- monday.com: [building with AI](https://developer.monday.com/api-reference/docs/build-on-monday-with-ai)
- Lark: [larksuite/cli](https://github.com/larksuite/cli)
- Figma: [Code Connect CLI](https://developers.figma.com/docs/code-connect/cli-reference/)
- Helio anycli: [definitions/tools](https://github.com/heliohq/anycli/tree/main/definitions/tools)
- Popularity:
  - [Zapier apps](https://zapier.com/apps)
  - [Composio toolkits](https://composio.dev/toolkits)
  - [Make integrations](https://www.make.com/en/integrations)
  - [Pipedream apps](https://pipedream.com/apps)
  - [PulseMCP servers](https://www.pulsemcp.com/servers)
  - [Smithery](https://smithery.ai)
