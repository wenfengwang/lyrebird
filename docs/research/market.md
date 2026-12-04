# Lyrebird: market estimate

This is a first estimate of the market Lyrebird can address and the revenue it could reach. It is built bottom-up from stated assumptions. Section 5 lists the reference data still needed to check it.

## 1. What the market is

Lyrebird's market is what companies pay each year to manage and govern the credentials their AI agents use with command-line tools and APIs:

- keeping credentials off the machines where agents run;
- recording what agents did with them (audit);
- stopping a credential everywhere at once (revocation);
- limiting what agents may do with them (rules and approval).

The horizon is about 2030.

## 2. Three scenarios

| Scenario | Paying organizations | Average price per year | Market per year | What Lyrebird could reach per year |
|---|---|---|---|---|
| Pessimistic | ~10,000 | ~$10k | ~$100M | $1–3M: a small, well-liked open-source tool; the best outcome is an acquisition |
| Median | ~50,000 | ~$40k | ~$2B | $30–100M: one of the leading players |
| Optimistic | ~150,000 | ~$80k | $10B+ | $300M+: the company that defines the category |

**What each scenario assumes:**

- **Pessimistic.** The function is absorbed by others. Sandbox platforms (E2B, Vercel, Cloudflare) add credential injection, 1Password moves its CLI plugins to remote injection, and service providers such as GitHub issue scoped short-lived tokens for agents. An independent product keeps only a niche.
- **Median.** Agent credential governance becomes its own category within non-human identity security. Buyers are companies with dozens of engineers or more that run agents in production, and the security team buys it. Pricing is per team or per agent.
- **Optimistic.** Agents become a main actor inside companies, not only for code: sales, operations and finance agents call many SaaS services. Every action of every agent passes through a governance layer. Pricing is per agent and per request, so revenue grows with the number of agents, not the number of people.

## 3. What decides the scenario

1. **Whether service providers issue scoped, short-lived tokens for agents natively.** If all of them do, keeping the credential off the machine is worth less. A single view of audit and rules across every service still has value, because no single provider offers it.
2. **Whether sandbox and agent platforms build this layer in.** If they build it in as a closed feature, the market moves toward pessimistic. If they open it to third parties, it moves toward median.
3. **Whether companies let agents outside software engineering use real credentials.** This decides whether the optimistic scenario is reachable.

The median scenario is the most likely. Point 1 will not happen at every provider at once, and companies need one view across all their services, which no single provider will offer.

## 4. How Lyrebird earns

- **Free and open source:** the client, the proxy, self-hosting and basic audit. Open source is required for trust: nobody hands every credential to a closed-source startup.
- **Paid:**
  - the hosted service;
  - team and enterprise features: SSO and SCIM, approval workflows, the rules engine, long audit retention and export, compliance certifications, keys held in the customer's own KMS, and support for private deployment.
- **Agent platforms:** sandbox platforms such as E2B and Daytona, and agent platforms such as Paddock, need this layer for the CLIs in their sandboxes. They can be charged per agent or per request.

**What protects the business.** Tool definitions and first-party CLIs are cheap to write and maintain with AI. That keeps Lyrebird's own costs low, and it also keeps a competitor's cost of copying the catalog low. The protection therefore comes from:

1. **Trust:** open source, self-hosting and compliance certifications.
2. **Approved OAuth applications.** One-click login to Notion, Slack or Google needs an OAuth application registered and approved with each provider; Google's review in particular takes time and a security assessment. Self-hosters must register their own, while the hosted service works out of the box.
3. **The governance layer**, with the rules and audit history customers build up in it.

**What remains costly even with AI.** Real accounts and test credentials for every service, so that end-to-end tests run against the real thing, and the providers' OAuth review processes, which are business processes rather than code.

**Risks.**

- Large players can add parts of this: 1Password already covers 95 CLIs, and sandbox platforms already inject headers.
- All requests pass through the proxy, so bandwidth costs and availability matter. Bulk downloads must bypass it, and an outage stops every tool at once.
- Early on, companies are slow to hand over core credentials. Individual developers and small teams, plus self-hosting, are the likely entry point.

## 5. Reference data still needed

The numbers in section 2 are assumptions. To calibrate them:

- revenue, funding and pricing of comparable companies: 1Password, Teleport, Infisical, Doppler, Aembit, Keycard, Composio, Arcade, StrongDM;
- the size of adjacent markets: secrets management, privileged access management, non-human identity security;
- the number of companies running agents in production, and how many engineers they have.
