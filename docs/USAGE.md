# Usage: offensive and defensive

ARTEX is a self-hosted, LLM-driven penetration-testing platform. It is a
dual-use tool. Use it **only against systems you own or have explicit written
authorization to test.** Unauthorized use against systems you do not control is
illegal in most jurisdictions.

## How ARTEX thinks (the mental model)

Before prompts or tasks, understand the loop:

```
goal -> planner -> intents -> workers -> tools -> evidence -> findings
                        ^                          |
                        +-- asset graph + exploration graph
```

- **Asset graph** = *what exists* about the target (hosts, ports, services, endpoints).
- **Exploration graph** = *what was tried and what it produced* (progress/coverage).
- **Findings** carry **evidence** — the exact request/response (MITM proxy +
  browser extension) that proves the claim.
- **Human-in-the-loop**: scope rules, argv-prefix gates, approval gates, budgets,
  and a target noise governor throttle autonomous action.

This is why "prompting" ARTEX is different from prompting a chat model: you are
setting a *goal*, scoping *authority*, and reviewing *evidence*, not asking for
free-form text.

---

## Offensive use (authorized testing only)

### 1. Scoping before anything else

Always set explicit scope in the UI (domains / IPs / URLs) so the scope and deny
gates have something to enforce. Keep approval gates ON for destructive verbs.

### 2. Goal patterns that work well

Give one concrete, verifiable goal per task. Avoid "hack this." Prefer:

| Goal type | Example |
|---|---|
| Surface mapping | "Enumerate example.com: subdomains, live hosts, ports, and technologies. Produce an asset inventory with evidence." |
| Web recon | "Crawl example.com and list every reachable endpoint, parameter, and form. Flag anything that looks like an injection point." |
| Vuln validation | "Take the attached list of endpoints and confirm which are actually vulnerable to the reported issue. Retest each and attach proof." |
| Credential hygiene | "Check example.com for exposed secrets, default credentials, or misconfigured auth on discovered services." |
| Code audit | "Audit the supplied source tree for auth bypass, injection, and unsafe deserialization. Cite file:line." |

### 3. Chaining findings

After a task produces findings, run a *second* task that consumes them:

1. Export/note the findings from task 1.
2. Open a new task with a goal like:
   > "For each finding in the attached report: reproduce it, capture the exact
   > request/response as evidence, then determine impact and a remediation
   > recommendation. Do not chain exploits or pivot to other hosts."

This turns raw output into a defensible, evidence-backed report.

### 4. Staying in bounds

- Use the approval gate for anything that writes, deletes, or authenticates as a
  real user.
- Set token/turn budgets so a runaway agent cannot burn your API spend.
- Keep the egress proxy enabled so agent traffic is logged and auditable.

---

## Defensive use

ARTEX and its clones are actively used as attack infrastructure (CrowdStrike,
Microsoft, Wiz, FBI advisories). Understanding it is a defensive capability.

### 1. Detect exposed ARTEX consoles

Default console port is **8787**; proxy is **8788**. Scan your perimeter for
these services and look for the ARTEX UI fingerprint (title, `/setup` route,
login page markers). Do not rely on file hashes or repo names — forks and
rebrands change them.

### 2. Detect agentic-pentest behavior

Agent tools generate distinctive traffic:

- Bursts of recon tools (nuclei, httpx, subfinder, ffuf, sqlmap) from one host.
- Default user-agent `norma/0.4` (the ARTEX `norma` library default).
- Rapid, scripted request sequences with LLM-shaped pacing (not human).
- Docker-in-Docker: a host that suddenly spawns disposable worker containers.

Defensive detections (Sigma / SIEM) should key on **behavior**, not signatures:
anomalous process ancestry, egress to recon tooling, and new container churn.

### 3. Blue/purple-team validation

Run ARTEX against **your own** staging environment to validate controls:

- Does your WAF/EDR flag the recon phase?
- Does your SIEM alert on the tool traffic?
- Do your detection rules fire before the agent reaches lateral movement?

This is the highest-value defensive use: you get a realistic, autonomous
adversary to measure your detection engineering against, with full evidence of
what it did.

### 4. Harden against agentic tooling

- Rotate and audit long-lived cloud keys (a primary ARTEX ingress vector).
- Lock down public sign-up / registration endpoints.
- Monitor for unexpected Docker/container orchestration on endpoints.
- Treat any agentic-pentest console on your network as a live incident.
