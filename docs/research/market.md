# Lyrebird: market estimate

This is a first estimate of the market Lyrebird can address and the revenue it could reach. It is built bottom-up from stated assumptions. Section 5 gives the reference data used to check it, and section 6 says what that data means for the scenarios.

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
| Optimistic | ~100,000 | ~$50k | ~$5B | $300M+: the company that defines the category |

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

## 5. Reference data

Figures come from company announcements, filings and analyst releases where possible. Anything taken only from an aggregator, a blog or a vendor-reported estimate without a primary source is marked [UNVERIFIED]. ARR is annual recurring revenue.

### 5.1 Comparable companies

| Company | What it sells | Revenue | Funding or valuation | Source |
|---|---|---|---|---|
| CyberArk | Privileged access, secrets, machine identity | Total ARR $1.44B at end of 2025; about 10,000 customers [UNVERIFIED] | Bought by Palo Alto Networks (below) | [CyberArk Q4 2025 results](https://www.nasdaq.com/press-release/cyberark-announces-record-fourth-quarter-and-full-year-2025-results-2026-02-04) |
| 1Password | Password and secrets manager, CLI plugins | ARR over $400M (Nov 2025); 180,000 business customers; over 75% of revenue from businesses | Last priced at $6.8B (2022) | [1Password press release](https://1password.com/press/2025/nov/1password-strengthens-leadership-amid-growth-milestone) |
| CrowdStrike identity | Identity protection inside CrowdStrike | Identity segment ARR over $435M (mid-2025) | — | [SiliconANGLE](https://siliconangle.com/2026/01/08/crowdstrike-acquires-just-time-access-startup-sgnl-740m/) |
| Teleport | Infrastructure access for people and machines | Not disclosed; about $31.5M [UNVERIFIED] | $169M raised; $1.1B valuation (Series C, 2022) | [Tracxn](https://tracxn.com/d/companies/teleport/__u1LHb686-_cKAtlsisdfY44fYnyGEGEdvjXlAbdy2D8) |
| Doppler | Secrets manager for developers | About $10M (2024) [UNVERIFIED]; 16,000 organizations (2022) | $20M Series A (2022); $29–45M raised in total, sources disagree | [TechCrunch](https://techcrunch.com/2022/04/27/doppler-lands-20m-to-help-companies-manage-their-app-secrets) |
| Infisical | Open-source secrets manager; Agent Vault proxy | Not disclosed; cash-flow positive at Series A | $16M Series A (Jun 2025); about $19M raised | [PR Newswire](https://www.prnewswire.com/news-releases/infisical-secures-16m-series-a-to-redefine-enterprise-secrets-identity-and-access-management-302475063.html) |
| Aembit | Workload and agent identity | Not disclosed | $25M Series A (Sep 2024); $36–60M raised, sources disagree | [Aembit FAQ](https://aembit.io/faq/), [Tracxn](https://tracxn.com/d/companies/aembit/__6JTIXUarqWoTXEKFBMr7tEUaipZSad5qbD_oN1lXfC8) |
| Keycard | Identity and access for AI agents | Not disclosed | $38M seed and Series A (Oct 2025; a16z, boldstart, Acrew) | [boldstart](https://boldstart.vc/news/keycard-solving-the-ai-agent-identity-and-access-problem-welcome-to-boldstart/) |
| Composio | Tool integrations and auth for agents | Not disclosed; over 200 customer companies | $25M Series A (Jul 2025, Lightspeed); about $29M raised | [Yahoo Finance](https://finance.yahoo.com/news/composio-raises-29m-solve-ais-130000885.html) |
| Arcade.dev | Agent authorization and tool execution | Not disclosed | $60M Series A (Jun 2026, SYN Ventures); $72M raised | [Arcade](https://www.arcade.dev/blog/arcade-series-a/) |
| Clutch Security | Non-human identity security | Not disclosed | $20M Series A (Jan 2025); $28.5M raised | [SecurityWeek](https://www.securityweek.com/clutch-security-raises-20-million-for-non-human-identity-protection-platform/) |
| Oasis Security | Non-human identity, agent access | Not disclosed | $120M Series B (Mar 2026); about $195M raised; then bought by Cyera (below) | [SiliconANGLE](https://siliconangle.com/2026/03/19/oasis-security-raises-120m-secure-non-human-identities-across-ai-cloud-environments/) |
| Astrix Security | Non-human identity security | Not disclosed | $45M Series B (Dec 2024); $85M raised; then bought by Cisco (below) | [Astrix](https://astrix.security/learn/news/astrix-raises-45m-series-b-to-redefine-identity-security-for-the-ai-era/) |
| StrongDM | Infrastructure access, just-in-time authorization | Not disclosed | Bought by Delinea (below) | [Delinea](https://delinea.com/news/delinea-acquires-strongdm-to-secure-ai-with-continuous-authorization) |
| Natoma | MCP gateway, agent access control | Not disclosed | About $7M seed; then bought by Snowflake (below) | [BankInfoSecurity](https://www.bankinfosecurity.com/snowflake-to-buy-startup-natoma-focused-on-ai-access-control-a-31808) |

None of the agent-identity or non-human identity startups has disclosed ARR. No independent startup in this space is known to have passed $100M ARR.

### 5.2 Acquisitions

| Buyer | Target | Price | Closed | Source |
|---|---|---|---|---|
| Palo Alto Networks | CyberArk | About $25B at announcement; $21.1B at closing share price | Feb 2026 | [Palo Alto Networks](https://www.paloaltonetworks.com/company/press/2025/palo-alto-networks-announces-agreement-to-acquire-cyberark--the-identity-security-leader), [Dealroom](https://dealroom.co/news/171612-palo-alto-s-cyberark-deal-25b-on-paper-21b-at-close-37b-now/) |
| Cyera | Oasis Security | About $1B | Sep 2026 | [Cyera](https://www.cyera.com/press-releases/cyera-completes-acquisition-of-oasis-security), [SecurityWeek](https://www.securityweek.com/cyera-acquiring-oasis-security-in-1-billion-deal/amp/) |
| CrowdStrike | SGNL (continuous identity) | About $740M | 2026 | [CrowdStrike](https://ir.crowdstrike.com/news-releases/news-release-details/crowdstrike-acquire-sgnl-transform-identity-security-ai-era), [CNBC](https://www.cnbc.com/2026/01/08/crowdstrike-ai-cybersecurity-sgnl-acquisition.html) |
| Cisco | Astrix Security | About $400M | Jun 2026 | [Cisco](https://blogs.cisco.com/news/cisco-announces-intent-to-acquire-astrix-security), [Calcalist](https://www.calcalistech.com/ctechnews/article/dy5obf581) |
| Okta | Permiso Security | Just under $200M (reported) | Aug 2026 | [SiliconANGLE](https://siliconangle.com/2026/12/01/okta-shares-fall-as-soft-fourth-quarter-profit-forecast-overshadows-third-quarter-beat) |
| Snowflake | Natoma | $128.3M ($110.5M stock, $17.7M cash) | Jun 2026 | [Snowflake 10-Q](https://www.sec.gov/Archives/edgar/data/0001640147/000164014726000037/snow-20260731.htm) |
| SailPoint | Entro Security | About $122.6M cash (filing); about $200M reported earlier | Jun 2026 | [Yahoo Finance](https://finance.yahoo.com/technology/ai/articles/sailpoint-sail-completes-acquisition-entro-162756226.html) |
| Okta | Axiom Security | $54M cash (filing); about $100M reported earlier | Sep 2025 | [Okta 10-K](https://www.sec.gov/Archives/edgar/data/1660134/000166013426000020/okta-20260131.htm) |
| Delinea | StrongDM | Not disclosed | Mar 2026 | [Delinea](https://delinea.com/news/delinea-acquires-strongdm-to-secure-ai-with-continuous-authorization) |

### 5.3 Public prices

| Product | Unit | List price | Source |
|---|---|---|---|
| Infisical Secrets Management | Identity (human or machine) per month | Free up to 5; Pro $20 (annual); Advanced $40 | [Infisical pricing](https://infisical.com/pricing) |
| Infisical Agent Vault | Brokered request | $1 per 10,000 requests; first 5,000 a month free | [Infisical pricing](https://infisical.com/pricing) |
| Aembit | Workload or agent per month | Teams from $20; free up to 10 workloads | [Aembit FAQ](https://aembit.io/faq/) |
| Doppler | User per month | Team $21; AI agents and non-human identities free on every plan | [Doppler pricing](https://www.doppler.com/pricing) |
| 1Password | User per month | Business $8.99; CLI and developer tools included | [1Password pricing](https://1password.com/business-pricing) |
| Keycard | Transaction | Team $500 a month with 100,000 transactions, then $1 per 1,000 [UNVERIFIED] | [GetApp](https://www.getapp.com/all-software/a/keycard/) |
| Arcade.dev | Tool call | Team $25 a month plus $0.01 per call | [Arcade pricing](https://www.arcade.dev/pricing) |
| Composio | Tool call | Free up to 10,000 calls a month; then $0.005 per call | [Composio pricing](https://composio.dev/pricing) |
| Teleport | Active user and protected resource | Not published; about $10–25 per resource per month [UNVERIFIED] | [Teleport pricing](https://goteleport.com/pricing/), [Vendr](https://www.vendr.com/marketplace/teleport) |

### 5.4 Adjacent markets

Analyst firms define these markets differently, and their figures disagree by a factor of two or more. Most of the firms below are syndicated market-research publishers, not Gartner or IDC; their figures are useful for scale only.

| Market | Estimate | Source |
|---|---|---|
| Secrets management | $4.22B (2025) to $8.05B (2030) | [Mordor Intelligence](https://www.mordorintelligence.com/industry-reports/secrets-management-solutions-market) |
| Secrets management | $2.43B (2025) to $7.86B (2034) | [Fortune Business Insights](https://www.fortunebusinessinsights.com/secrets-management-solutions-market-119244) |
| Secrets management | $4.65B (2025) to $18.92B (2035) | [SNS Insider](https://www.snsinsider.com/reports/secrets-management-solutions-market-11487) |
| Privileged access management | $4.16B (2025) | [Meticulous Research](https://www.meticulousresearch.com/product/privileged-access-management-market-7158) |
| Privileged access management | $4.87B (2025) to $6.27B (2026) | [Research and Markets](https://www.researchandmarkets.com/reports/5782834/privileged-access-management-solutions-market) |
| Privileged access management | $3.29B (2025) | [Emergen Research](https://www.emergenresearch.com/industry-report/privileged-access-management-market) |
| Non-human identity | $9.45B (2024) to $18.71B (2030) | [MarketsandMarkets](https://www.marketsandmarkets.com/PressReleases/non-human-identity-nhi-access-management.asp) |
| Non-human identity | About $5.0B (2024) to $11.1B (2030) | [Frost & Sullivan](https://store.frost.com/non-human-identity-solutions-global-2024-2030.html) |
| Non-human identity | $21.16B (2030) | [The Business Research Company via EIN Presswire](https://www.einpresswire.com/article/955530778/the-non-human-identity-nhi-access-management-market-is-projected-to-grow-at-a-17-4-cagr-by-2030) |
| Securing AI | About $2.8B (2026), $4.8B (2027), $7.7B (2028) | [Gartner](https://www.gartner.com/en/newsroom/press-releases/2026-08-26-gartner-forecasts-the-market-for-securing-ai-will-reach-almost-5-billion-in-2027) |
| Securing AI | About $16B (2030) [UNVERIFIED] | [Software Strategies Blog, citing Gartner](https://softwarestrategiesblog.com/2026/11/30/ai-security-market-size-forecasts-compared-2030/) |
| Enterprise AI coding agents | $9.8–11B annualized (Apr 2026) | [Gartner](https://www.gartner.com/en/articles/enterprise-ai-coding-agent-market) |

The disagreement is largest for non-human identity: 2030 estimates run from about $11B to $21B. The PAM estimates for 2025 cluster at $3.3–4.9B, which matches the size of its leader: CyberArk alone had $1.44B ARR.

### 5.5 Adoption

| Measure | Figure | Source |
|---|---|---|
| Professional developers worldwide | 36.5M (early 2025); about 38.4M (Q3 2025). All developers: 47–48M | [SlashData](https://www.slashdata.co/blog/global-developer-population-trends-2025-how-many-developers-are-there) |
| GitHub accounts | Over 180M (2025); not a count of working developers | [GitHub Octoverse 2025](https://github.blog/news-insights/octoverse/octoverse-a-new-developer-joins-github-every-second-as-ai-leads-typescript-to-1/) |
| Developers using AI agents | 31% (23% at least weekly), 2025 survey; 59% in a smaller April 2026 pulse survey, not directly comparable | [Stack Overflow](https://stackoverflow.co/company/press/archive/stack-overflow-2025-developer-survey/), [Stack Overflow blog](https://stackoverflow.blog/2026/10/01/a-look-back-before-we-look-forward-a-developer-survey-retrospective/) |
| Organizations scaling agents | 23% scaling an agentic system somewhere, 39% experimenting; no more than 10% scaling in any one function (2025) | [McKinsey, State of AI 2025](https://www.mckinsey.com/~/media/mckinsey/business%20functions/quantumblack/our%20insights/the%20state%20of%20ai/november%202025/the-state-of-ai-in-2025.pdf) |
| Enterprise apps with task-specific agents | Under 5% (2025) to up to 40% (end of 2026), forecast | [Gartner](https://www.gartner.com/en/newsroom/press-releases/2025-08-26-gartner-predicts-40-percent-of-enterprise-apps-will-feature-task-specific-ai-agents-by-2026-up-from-less-than-5-percent-in-2025) |
| Agentic AI projects canceled | Over 40% by end of 2027, forecast; reasons include inadequate risk controls | [Gartner](https://www.gartner.com/en/newsroom/press-releases/2025-06-25-gartner-predicts-over-40-percent-of-agentic-ai-projects-will-be-canceled-by-end-of-2027) |
| Cursor | Over 50,000 enterprises; $3–4B ARR (mid-2026) [UNVERIFIED] | [Wikipedia](https://en.wikipedia.org/wiki/Cursor_(company)) |
| Claude Code | Run-rate revenue over $2.5B, more than half from enterprises (Feb 2026) | [Anthropic](https://www.anthropic.com/news/anthropic-raises-30-billion-series-g-funding-380-billion-post-money-valuation) |
| Anthropic business customers | Over 300,000 (Sep 2025) | [CNBC](https://www.cnbc.com/2026/01/21/openai-anthropic-enterprise-davos.html) |
| GitHub Copilot | Over 20M all-time users; 90% of the Fortune 100 (Jul 2025) | [TechCrunch](https://techcrunch.com/2025/07/30/github-copilot-crosses-20-million-all-time-users/) |

**How companies handle agent credentials.** A 1Password survey (May–June 2026; 1,000 US employees at companies with 250+ staff, half developers, half IT and security; run by a vendor in this market) found that ([1Password](https://1password.com/blog/survey-ai-agent-adoption-is-outpacing-governance)):

- 46% of developers use AI agents in production, and 45% more expect to within two years;
- 40% of developers give agents persistent access that is not revoked after the task;
- 24% of developers hardcode credentials, 20% share them over Slack or email, and 43% use no dedicated secrets manager;
- 71% report gaps in seeing which agents use which credentials;
- 47% of developers say an agent took an unintended action after following instructions in untrusted content;
- only 33% of developers say they have a secure way to use agents.

Scanning data points the same way: GitGuardian counted 28.65M new hardcoded secrets on public GitHub in 2025, up 34% [UNVERIFIED]. Vendor reports put non-human identities at 82 to 144 per human in companies that run agents [UNVERIFIED].

## 6. Calibration

**What the data supports.**

- **The problem is real and widespread.** Agents run in production at about half of mid-size and larger US companies, and a large share of developers hardcode credentials or give agents persistent access. Fewer than a third say they have a secure way to use agents.
- **The pessimistic path is already happening.** In about a year, nine identity companies were bought by platforms: CyberArk, Oasis, SGNL, Astrix, Permiso, Natoma, Entro, Axiom and StrongDM. Doppler makes agents and non-human identities free, and 1Password includes its CLI tools in the $8.99 business seat. Agent-identity startups were bought for $54M to $1B before disclosing meaningful revenue. The pessimistic outcome, "the best outcome is an acquisition", has a price range: $50–150M for a small team with a product, more for a company with a customer base.
- **The median market of about $2B is plausible.** It equals about 10–20% of the 2030 non-human identity estimates ($11–21B), and about a quarter of Gartner's 2028 securing-AI forecast ($7.7B). The 50,000 paying organizations fit the adoption data: Cursor alone reports over 50,000 enterprises and Anthropic over 300,000 business customers. An average of $40k a year matches list prices for a company with about 100 engineers and 100 agents at $20 per identity per month (Infisical, Aembit).
- **Lyrebird's median share of $30–100M is at the top of what comparables reached.** No independent agent-identity startup has disclosed $100M ARR; Doppler is reported near $10M [UNVERIFIED]. The lower end, $30M, is the more realistic target.

**What the data contradicts.**

- **The optimistic market of 150,000 organizations at $80k ($12B).** No comparable combines that many customers with that price. Companies with a very large customer count sell cheaply: 1Password has 180,000 business customers and about $2k of revenue per customer. Companies with a high average price have few customers: CyberArk has about 10,000 customers and about $144k of ARR per customer, after twenty years as the PAM leader. A $12B market would be about three times today's entire PAM market and close to the largest 2030 estimate for the whole non-human identity market.
- **Per-request pricing as the driver of optimistic revenue.** Public per-request prices are tiny: $0.0001 per request at Infisical Agent Vault, $0.005 at Composio, $0.01 at Arcade. Usage grows revenue, but at these prices it does not turn into $80k per organization without very large volumes.

**What changes.** The optimistic row in section 2 now reads about 100,000 organizations at about $50k, about $5B a year. That still assumes agents across every department and a price above anything a large-customer-count vendor charges today, but it stays within the analyst range for non-human identity and below Gartner's securing-AI forecasts. Lyrebird's optimistic reach of $300M+ is unchanged: at $5B it means about 6% of the market, less than CyberArk's share of PAM. The pessimistic and median rows are unchanged.

**What to watch.** Whether Infisical, an open-source competitor with an agent proxy and per-request pricing, turns Agent Vault into a paid product at scale; whether Gartner or IDC publish a separate forecast for agent identity; and whether the remaining independent startups (Keycard, Aembit, Arcade, Composio, Clutch) disclose revenue or are bought.

## 7. What Lyrebird could sell for as the leading open-source project

This section assumes the direction holds (the median scenario or better) and that Lyrebird becomes the most-used open-source project in the category. Being the leading open-source project brings adoption and a de facto standard; it does not bring revenue by itself. The price depends mainly on when a sale happens and how much revenue exists by then.

| Stage | Situation | Likely price | Basis |
|---|---|---|---|
| Early | 2–3 years in; the open-source standard in agent platforms and among developers; revenue $2–10M a year | $100–500M | Bought for distribution, the standard and the team. Comparable sales in section 5.2: Natoma $128M, Entro ~$123M, Permiso ~$200M, Astrix ~$400M |
| Middle | Revenue $30–50M a year, growing fast | $0.6–1.5B | About 20–30 times revenue. Comparable sales: SGNL ~$740M, Oasis ~$1B |
| Category leader | Revenue $100M+ a year | $1.5–3B, more over a longer horizon | About 15–25 times revenue; CyberArk sold for about 15 times. In a ~$2B market, a 10–20% share is $200–400M of revenue, which at these multiples is $3–8B. HashiCorp, the open-source infrastructure standard of its era, sold to IBM for $6.4B |

**Who would buy.** Identity and security platforms that bought in this space over the last year (Palo Alto Networks, CrowdStrike, Cisco, Okta, SailPoint, Cyera), credential vendors such as 1Password, and platforms where agents run (Cloudflare, Vercel, GitHub and Microsoft, sandbox providers).

**What moves the price up.** Agent platforms adopting Lyrebird as their default credential layer; approved OAuth applications with many providers; enterprise customers paying for the governance layer.

**What moves it down.** Service providers issuing scoped agent tokens natively; a large vendor shipping an equivalent built-in feature before Lyrebird has revenue.

These prices are estimates from the comparable sales and multiples above, not from offers or valuations of Lyrebird.
