# Prompt library

A curated set of task "goals" (planner prompts) that make ARTEX useful fast. In
ARTEX the goal is what you type into a task; the planner decomposes it into
intents and the workers execute. Treat each entry below as a reusable template —
swap in your target and constraints.

> Authorized targets only. Keep approval gates on for destructive actions.

## How to use these

1. Set scope first (domains/IPs/URLs).
2. Pick a goal, replace `TARGET` with your scope, tighten constraints.
3. Run it, review the asset graph + findings.
4. Feed the findings into a **chaining** prompt (last section) for the next pass.

---

## 1. Orientation — "what can this thing see/do?"

Use these after a first run to make sense of what ARTEX produced.

```
Summarize the current asset graph and exploration graph. List every asset
discovered, its status, what has been tested, and what has NOT been tested yet.
```
```
Explain, in plain language, what the last task did step by step: which intents
were created, which tools ran, what each produced, and what remains open.
```
```
Read the attached findings and group them by root cause. For each group, state
the single underlying weakness and how many findings trace back to it.
```

## 2. Recon & asset mapping

```
Enumerate TARGET: discover subdomains, resolve them, identify live hosts, open
ports, and service banners. Record every asset with the evidence (DNS record,
HTTP response) that proves it. Do not run intrusive checks.
```
```
Map the full attack surface of TARGET into the asset graph. Prefer passive
sources and light fingerprinting. Output a coverage report listing what was
found and what still needs deeper inspection.
```
```
For TARGET, enumerate web technologies, frameworks, and versions. Cross-reference
each against known CVEs and list which are plausibly applicable. Attach the
fingerprint evidence for each.
```

## 3. Web application testing

```
Crawl TARGET and enumerate every reachable endpoint, parameter, form, and
upload point. For each, note whether it is authenticated or unauthenticated.
Produce a table with evidence.
```
```
Test TARGET for injection vulnerabilities (SQLi, XSS, SSTI, command injection,
path traversal) on the endpoints discovered in the previous task. For each
finding, attach the exact request and response that proves it. Do not exploit
beyond proof of concept.
```
```
Review TARGET's authentication and session handling: account enumeration,
weak password policy, missing rate limiting, session fixation, and JWT
misconfiguration. Report with evidence.
```
```
Check TARGET for broken access control: test horizontal and vertical privilege
escalation on the discovered endpoints. Confirm each with a request/response
pair. Do not modify production data.
```

## 4. API testing

```
Enumerate the API surface of TARGET from its schema/docs and traffic. List every
endpoint, method, parameter, and auth requirement into the asset graph.
```
```
Test TARGET's API for mass assignment, IDOR, missing object-level authorization,
and insecure direct object references. Attach proof for each confirmed issue.
```
```
Fuzz TARGET's API for undocumented parameters and hidden endpoints using the
captured traffic as a seed. Report anything unexpected with evidence.
```

## 5. Code / dependency audit

```
Audit the supplied source tree for security defects: injection, auth bypass,
unsafe deserialization, hardcoded secrets, and path traversal. For every finding
cite file:line and explain the exploit path and remediation.
```
```
Review the dependency manifest for known-vulnerable packages. For each, state
the CVE, whether it is reachable from attacker input, and the fix version.
```
```
Compare the front-end and back-end authorization logic and list every place
where a client-side check is not enforced server-side.
```

## 6. Findings triage & report

```
Take the attached findings and produce a severity-ranked report: for each, the
affected asset, the vulnerability, the proof (request/response), the impact,
and a concrete remediation. De-duplicate findings that share a root cause.
```
```
For each finding, retest it to confirm it is real and not a false positive.
Attach fresh evidence. Mark any finding you could NOT reproduce.
```
```
Convert the findings into a remediation plan ordered by risk, with the exact
change required for each and the effort/risk of that change.
```

## 7. Chaining — making sense across runs

These are the highest-leverage prompts: they turn a pile of findings into a
coherent picture and drive the next task.

```
Read all findings so far and identify the common root causes. Then propose the
next single test objective that would confirm or rule out the most important
hypothesis, and explain why it is the highest-value next step.
```
```
Build a kill-chain view of the target from the asset graph: what an attacker
would need to go from external foothold to critical impact. List the gaps in
our current evidence that prevent confirming each step.
```
```
Given the findings, which three assets are the most exposed and why? For each,
give the exact evidence and the next test that would determine real-world
impact.
```
```
Summarize the exploration graph into a coverage matrix: technique/asset vs
tested/untested. Highlight the highest-risk untested cells.
```

## 8. Defensive / purple-team prompts

```
Act as a blue-team reviewer. For each finding, list the detection that would
have caught the activity (log source, SIEM rule, EDR signal) and whether it
currently exists in a typical deployment.
```
```
After this test completes, list every observable artifact it left behind
(processes, network requests, files, user agents, containers) that a defender
could use to detect it. This is for detection engineering on our own systems.
```
```
Generate a runbook for the SOC: how to detect and respond to this class of
agentic penetration testing tool, keyed on behavior rather than signatures.
```

---

## Tips

- **One goal per task.** A focused goal produces cleaner evidence and a tighter
  exploration graph than a broad "find everything."
- **Prefer "confirm with evidence" phrasing.** It forces ARTEX to attach
  request/response proof instead of asserting.
- **Use the approval gate** for any verb that writes, deletes, or logs in.
- **Budget every task** (token/turn) so a wandering agent cannot drain your API
  spend.
- **Feed findings forward.** The chaining section is where ARTEX outshines a
  point-and-shoot scanner: it can reason across evidence and direct the next step.
