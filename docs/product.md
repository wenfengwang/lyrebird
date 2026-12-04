# Lyrebird: product definition

This is the first requirements and definition document for Lyrebird. It says what problem Lyrebird solves, what it is, how it works, what it does not protect against, and which questions are still open.

## 1. The problem

Command-line tools are how both people and AI agents act on the world: `gh`, `aws`, `stripe`, `vercel`, `supabase`, `gcloud` and many more. Language models already know these tools well, so an agent can use them without learning anything new.

Every one of these tools needs a credential, and every one keeps it on the machine where it runs:

- `gh auth login` writes a token to `~/.config/gh/hosts.yml`.
- `aws configure` writes keys to `~/.aws/credentials`.
- Other tools read an API key from an environment variable.

On a developer's laptop this is an accepted risk. On a machine where an AI agent runs, it is not:

- **The agent can read the credential.** Anything the tool can read, a command the agent runs can read too, with `cat`, `env` or the tool's own "print my token" command.
- **One prompt injection is enough to steal it.** A web page, an issue or an email the agent reads can tell it to send the token somewhere. Once stolen, a long-lived token works from anywhere until someone notices and revokes it. Reported incidents against coding agents follow exactly this pattern.
- **Every tool logs in differently and stores its credential differently.** There is no single place to see which credentials a machine holds, what was done with them, or to revoke them.

## 2. What exists today

Each existing product solves part of this. None of them does all of it.

| Product | What it does | What is missing |
|---|---|---|
| [1Password Shell Plugins](https://www.1password.dev/cli/shell-plugins/) | Stores the credentials of about 95 CLIs (aws, stripe, gh, terraform, …) in 1Password and supplies them when the tool runs | The credential is injected into the local process, so code on that machine can still read it |
| [Airlock](https://github.com/calebfaruki/airlock) | Replaces CLIs in a container with shims that ask the host to run the real command under a policy | One host only; no remote service, no package management |
| Helio's bashd | Runs tool commands on a server that holds the credentials, with approval for commands that change things | Its own command surface (`bashd slack -- …`), not the official CLIs; tools that run an external binary, such as `gh` and `aws`, are excluded |
| [datawhale/anycli](https://github.com/datawhalechina/anycli) | A catalog and installer of CLIs for agents | Installs only; no credentials, no proxy |
| [Infisical Agent Vault](https://github.com/Infisical/agent-vault), [AgentCordon](https://github.com/agentcordon/agentcordon), Authsome | A proxy that adds credentials to HTTP requests | No CLI installation and no CLI login |
| E2B, Vercel, Cloudflare, Modal, Daytona sandboxes | The sandbox's egress proxy adds credentials to requests for listed hosts | Tied to one sandbox platform; each user configures hosts and headers by hand per tool |

## 3. What Lyrebird is

Lyrebird is an open-source package manager and proxy for command-line tools, built so that **credentials never live on the machine where the tools run**.

- `lyre install aws` installs a local `aws`. It takes the same commands and flags, prints the same output and returns the same exit codes as the official one. People and agents use it exactly as they would the official tool.
- Logging in happens against the Lyrebird server, and the credential is stored there. The local machine never holds it.
- Lyrebird maintains, in one place, what each supported tool needs: how it is installed, how it logs in, and how its requests are authenticated. Supporting a new tool means adding its definition, not building a new integration.
- Some popular services have no official CLI, or only one for building apps on them (Slack's CLI, for example, builds Slack apps and does not cover everyday use of Slack). For these, Lyrebird writes its own **first-party CLI** over the service's API. It is installed and logged in the same way, and its credential also stays on the server.

The name comes from the lyrebird, an Australian bird that imitates any sound it hears, camera shutters and chainsaws included, so closely that the copy cannot be told from the original. The local `aws` is such a copy: it behaves exactly like the real one, and the real keys are elsewhere.

## 4. Requirements

1. **Same behaviour as the official tool.** Commands, flags, output, exit codes, standard input, interactive prompts and local files work as with the official tool. A user or an agent does not need to know Lyrebird is there.
2. **No credential on the local machine.** No file, environment variable or process memory on the machine where the tool runs contains a real credential.
3. **Login on the server.** A user logs a tool in through Lyrebird, and the credential is stored by the server.
4. **One place for everything.** The server shows which credentials exist, records every request made with them, and can revoke any of them at once.
5. **Open source and self-hostable.** Users hand the server every credential they own, so they must be able to run it themselves.

## 5. How it works

### 5.1 The pieces

- **The client, `lyre`.** It installs a pinned version of each tool and wraps it. It is used only to install, log in and manage; day to day, users type `aws` or `stripe`.
- **The server.** It stores credentials, runs the proxy or the remote execution described below, and keeps the request log.
- **The tool definitions.** One per supported tool: how to install it, which hosts it calls, where its credential goes in a request, how it logs in, and which of the two routes below it uses.
- **The first-party CLIs.** Lyrebird's own CLIs for services without an adequate official one. They are written and kept up to date with AI; what stays costly is real test accounts for every service and the providers' OAuth review processes.

### 5.2 Two routes, chosen per tool

Tools authenticate in different ways, and no single mechanism covers all of them. Each tool's definition picks the route that fits.

**Route A: the real tool runs locally, with a fake credential, through a remote proxy.**

- The local wrapper runs the official binary with a placeholder credential, routes its HTTPS traffic through the Lyrebird proxy, and makes it trust the proxy's certificate authority.
- The proxy recognizes the tool's hosts and replaces the credential header with the real value. A header the tool sets with the same name is overwritten.
- The proxy must run remotely. A proxy on the same machine would put the credential back on it.
- **Fits** tools whose requests carry a token in a header: `gh`, `git` over HTTPS, `stripe`, `vercel`, `supabase`, `linear`, most REST API CLIs.
- **Why it is preferred where it fits:** the official binary runs unchanged on the local machine, so behaviour is identical by construction, including local files, interactive prompts and terminals.
- **Known constraints**, confirmed on E2B's implementation of the same mechanism:
  - Runtimes keep separate trust stores. curl and git use the system store; Python `requests` needs `REQUESTS_CA_BUNDLE` and Node needs `NODE_EXTRA_CA_CERTS`. Java and Go have their own rules.
  - Plain HTTP and non-HTTP protocols are not covered.
  - Tools that pin certificates reject the proxy.
  - Some headers need building, not only substituting: `git` over HTTPS sends `Authorization: Basic base64(x-access-token:TOKEN)`, so the server computes that value.

**Route B: the tool runs on the server, and the local tool is a shell.**

- The local shell sends the arguments, standard input, working directory and environment to the server. The server runs the official tool with the real credential and streams standard output, standard error and the exit code back.
- **Fits** tools that Route A cannot serve: requests signed with a secret key (`aws` SigV4), short-lived OAuth tokens that need refreshing (`gcloud`), databases and SSH.
- **Hard parts:**
  - **Local files.** `aws s3 cp ./a.zip s3://…` reads a file on the caller's machine, so the server must read and write the caller's files over a channel back to it. bashd does this with a file relay.
  - **Interactive use.** Pagers, prompts and long-running commands such as `stripe listen` need a terminal and a two-way stream.
  - **Local configuration.** Profiles, regions and environment variables such as those in `~/.aws/config` must reach the server's run.
  - **Isolation on the server.** The server runs arguments chosen by the caller, so each run needs its own sandbox.

For request signing there is a third option: the proxy re-signs requests in Route A. Fly.io's Tokenizer already re-signs AWS SigV4 requests, so this works, but it is tool-specific.

### 5.3 Login

A user logs in through `lyre login <tool>`; the credential goes to the server.

- **API keys** are the simplest: the user pastes the key, and it goes to the server.
- **OAuth** gives a better experience but needs an OAuth application registered with each provider.
- **Single sign-on**, such as AWS SSO, is the hardest.

## 6. What the server adds: audit, revocation and rules

Every request a Lyrebird tool makes passes through the server, as a proxied HTTP request (Route A) or as a whole command (Route B). That gives the server three abilities that a credential stored on the local machine cannot have. Beyond keeping the credential off the machine, they are much of Lyrebird's value.

### 6.1 Audit

The server records every request: which machine or agent made it, with which tool and which credential, when, which host, method and path it called (Route B: the full command line), and the response status.

For example, when an agent runs `gh pr merge 123`, the record says that agent X, at a given time, used the GitHub credential to call `PUT /repos/foo/bar/pulls/123/merge`, which returned 200.

With credentials on each machine, these calls are scattered across machines, and what an agent actually did is hard to reconstruct afterwards.

### 6.2 Revocation in one place

The credential exists only on the server. Disabling or deleting it there stops the tool on every machine at once. Nobody has to find credential files machine by machine, and no machine is missed. When something looks wrong, a credential can be disabled first and restored after the investigation.

### 6.3 Rules on requests

The server can decide which requests go through. For example:

- an agent's GitHub credential is read-only: only `GET` requests pass;
- a credential reaches only certain repositories;
- requests that change something (merging a pull request, a refund, deleting a resource) wait for a person to approve them.

Rules are the most valuable of the three, because they address the limit in section 7: the agent cannot read the credential, and even when prompt-injected it can act only within what the rules allow.

What a rule can see depends on the route:

- **Route A:** the server sees HTTP requests, so rules match host, method and path. It does not see the command the user typed.
- **Route B:** the server runs the command, so rules can match the command line, for example "never `aws s3 rm`".

Audit and revocation follow directly from the design. Rules are the most complex and remain an open question (section 9).

## 7. What Lyrebird does not protect against

These limits are shared by every product in section 2. Lyrebird states them plainly.

- **It prevents theft, not misuse.** The agent cannot read the credential, but it can still make any request the credential allows. Requests that matter must be limited by the credential's own scope, or by rules on the server (section 6.3).
- **Echoed values return.** If a service copies a request header into its response, the real value reaches the local machine. Only services that do not do this should be bound.
- **Anything outside Lyrebird is outside Lyrebird.** A tool logged in directly, without Lyrebird, keeps its credential on the machine as before.

## 8. Relationship to Paddock

Paddock is an agent platform whose agents run in sandboxes. Paddock keeps secrets out of its sandboxes by binding each secret to hosts and having the sandbox provider add it to requests (Route A, on the sandbox platform). That does not cover tools logged in inside the sandbox, or tools such as `aws` and `gcloud`.

Lyrebird is a separate product, usable by any agent platform or person. Paddock needs nothing special for it: Lyrebird is installed in a sandbox like any other tool, by the template's setup.

## 9. Open questions

1. The first set of supported tools, and the first first-party CLIs. The research gives candidates:
   - `docs/research/cli-survey.md`: about 55 credentialed CLIs, how each authenticates, and a first set for Route A (gh with git over HTTPS, stripe, vercel, supabase, wrangler).
   - `docs/research/homebrew-and-first-party.md`: the 143 credentialed CLIs with at least 10,000 Homebrew installs a year, and first-party candidates (wave 1: Slack, Microsoft 365, Linear, Zendesk, ClickUp, Mailchimp).
   - AI coding agents (codex, claude-code, opencode, gemini-cli) are now the largest group of credentialed CLIs on Homebrew; most log in with OAuth and refresh tokens, so the server must mint their tokens.
2. Whether Route B, Route A with re-signing, or both serve `aws`.
3. Login methods in the first version: API keys only, or OAuth too.
4. Rules on requests (section 6.3): whether they are in the first version, and when.
   - How rules are written, given that Route A sees only host, method and path, and Route B sees the command line.
   - How an approval reaches a person, and how the waiting tool behaves while it waits (block, time out, fail).
5. What the audit log records exactly (for example request and response bodies or not), and how long it is kept.
6. The language and storage of the server and client.
7. The license.
