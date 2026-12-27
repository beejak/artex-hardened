---
name: blast-radius
description: "Invoke after a confirmed finding or a fact that pins a vulnerable component, to expand one confirmed vuln into its full blast radius. Enumerate every other asset/endpoint that shares the same component (technology fingerprint, framework, shared root_domain, shared IP/CIDR, app/bundle, endpoint pattern), test each independently with its own proof, and report each confirmed instance on its own asset. Never assume the vuln carries over: re-prove per host and keep per-surface coverage honest."
---

# Blast radius (one confirmed vuln -> every affected surface)

ARTEX rewards breadth: a single confirmed finding is the seed for a sweep, not the
endpoint. When you have proven a vulnerability on one asset, find every other
authorized surface that runs the **same vulnerable component** and prove it there too.
Each host gets its own evidence and its own finding. Scope/authorization, the
`intercept`/`guard` layer, and the standing finding-quality + adversarial gates all
still apply; a shared fingerprint is a hypothesis until re-proven on that host.

## 1. Pin the shared component

From the confirmed finding (`list_findings`, `node_detail`) or fact (`list_facts`,
`node_detail`), extract the **transferable identifier** — the thing that is likely to
be identical across hosts:

- **technology / framework**: `list_assets` field `technology` (`==` exact, `=` fuzzy),
  e.g. `technology==shiro`, `technology=laravel`, `technology=grafana`.
- **shared root_domain / domain**: subdomains and services under the same apex.
- **shared IP / CIDR**: one host serving many vhosts; `list_assets` `ip`, or
  `bound_domains` on an `ip` asset.
- **app / bundle**: same `app_name` or `bundle_id` (mobile backends, shared admin).
- **endpoint pattern**: same path shape (`/api/v1/users/{id}`) or method across hosts.
- **fingerprint**: same `favicon_mmh3`, `page_title`, or `status_code` signature.

Record this as a fact with `record_fact` (`confidence=observed`, `source=tool_output`,
`asset_ids` = the seed asset(s), `intent_id` = current) so the seed is anchored in the
graph and the sweep is reproducible.

## 2. Enumerate candidates

- `list_assets` with a DSL on the shared field, e.g. `technology==shiro`,
  `root_domain=example.com`, `ip==203.0.113.7`, `status_code>=400 AND technology=nginx`.
  Page with `limit`/`offset`; don't rely on the default 10.
- Cross-check `list_untested_assets` to prioritize surfaces with no fact anchor yet
  (these are the highest-value, unclaimed breadth).
- For an IP asset, read its `bound_domains` and enumerate the hosted `service`/
  `endpoint` assets that share it.

## 3. Re-prove per host (do not assume)

The same fingerprint does not prove the same vuln. For each candidate:

- Run the original PoC (or the minimal variant) against **that** host.
- Capture the response for **that** host: `traffic_search` / `traffic_get`, or a
  verbatim tool output line for non-HTTP.
- On success, `report_finding` with **that host's asset id** in `asset_ids`, its own
  `evidence`, and `traffic_refs` bound to **that host's** traffic (roles
  `proof`/`verification`). If the advisory duplicate check suppresses it as a
  "duplicate" of the seed, use `force_register` only when it is genuinely a different
  host/endpoint/root cause — say so in `confidence_rationale`.
- On failure or no repro, `record_fact` with `confidence=observed` and an honest
  `outcome` (`negative`/`blocked`/`incomplete`) — a negative is still a result and
  keeps the graph truthful.
- `record_coverage` per surface you close: `risk_area` = the vuln class,
  `outcome=no_issue_found`/`ruled_out`/`reported` with `evidence` = the fact/traffic id.

## 4. Sweep iteratively, don't stall

- Each confirmed host can itself expose a new shared identifier (a new technology, a
  new upstream IP); loop back to step 1.
- Chain the work as intents: `add_intent` with `asset_ids` = the next candidate set
  and `parent_ids` = the seed finding/fact node id, so the graph links the sweep to
  its origin.
- Stop when the shared component is exhausted (all candidates re-proven or ruled
  out), not when you hit a round limit. Declare exhaustion only with a
  `record_coverage` `discovery_artifact` listing what was enumerated.

## Discipline

- **Re-prove, never copy-paste.** One `report_finding` per host, per endpoint, with
  its own evidence. Do not merge multiple hosts into one finding.
- **Breadth is not noise.** A negative on a shared fingerprint is a fact, not a
  finding; do not report it as a vuln. Keep third-party intel out of the sweep.
- **Stay in scope.** Only enumerate assets `list_assets` returns inside this task's
  scope; do not reach unapproved hosts to "complete the sweep".
