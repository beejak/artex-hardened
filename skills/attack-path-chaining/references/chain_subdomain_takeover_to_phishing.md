# Chain: subdomain takeover → trusted-origin phishing

Convert a dangling CNAME into a takeover, then use the trusted origin to steal
credentials or bypass an origin/CSP allowlist.

## Stage 1 — find a dangling record

- Enumerate subdomains (`list_assets` by `record_type=CNAME`, or DNS lookups) and
  find CNAMEs whose target is unclaimed or returns an NXDOMAIN/provider error
  page (GitHub Pages, S3, Heroku, Azure, Fastly, etc.).
- `record_fact` (`confidence=observed`, `evidence` = the CNAME + the provider
  error/NXDOMAIN response).

## Stage 2 — claim and prove control (only if authorized)

- Takeover is a *state change* on a third-party service — only proceed if the
  engagement explicitly authorizes claiming the dangling resource. Record prior
  state and keep a cleanup ledger.
- Claim the resource on the provider and serve a benign marker file; fetch it via
  the target subdomain to prove control. `record_fact` (`confidence=observed`,
  `evidence` = the marker fetch) and `record_capability` (`verb=serve`,
  `object` = the subdomain, `proving_ids` = the fact id).

## Stage 3 — weaponize as a trusted origin

- The controlled subdomain sits on the target's registrable domain, so it inherits
  trust:
  - **Phishing**: host a credential-harvesting page (test accounts only; never
    harvest real users).
  - **Cookie/scope abuse**: read cookies scoped to the parent domain; if the app
    sets cookies on `.example.com`, the subdomain can receive them.
  - **CSP/origin bypass**: if a CSP or OAuth allowlist trusts the origin, the
    takeover unlocks an XSS→token chain (see `chain_xss_to_account_takeover.md`).
- `record_fact` for the inherited trust; `add_intent` for the follow-on chain.

## Stage 4 — report

`report_finding` (`vulnclass=subdomain_takeover`, `severity` per the trusted
origin's reach) with the dangling CNAME + the proof of control. If claiming is not
authorized, report the *dangling record* (a real finding) and note the takeover
as the demonstrated impact, not an action taken.
