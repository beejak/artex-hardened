---
name: attack-path-chaining
description: "Invoke when you hold one or more low/mid-severity primitives (XSS, SSRF, exposed secrets, a credential, a subdomain takeover, a misconfigured CORS/redirect, an admin reachable only from inside) and want to escalate them into a higher-impact path. Model each primitive as a capability, chain hops end-to-end, prove every hop with fresh evidence, and report the compound impact. Never skip a hop: a chain is only as strong as its weakest proven link."
---

# Attack-path chaining (primitives -> compound impact)

A single primitive can be `low`; the path it opens can be `critical`. When you hold
a primitive that is real but underwhelming on its own, look for the **next hop** it
unlocks and prove the chain end-to-end. Scope/authorization, `intercept`/`guard`, and
the standing finding-quality + adversarial gates apply at every hop; a hop is a
hypothesis until its own evidence lands.

## References (read the one matching your primitive)

- `references/finding_chainer.md` — doctrine for turning isolated findings into
  verified attack paths (capability inventory, joins, hop-by-hop proof).
- `references/chain_xss_to_account_takeover.md` — XSS → session theft → ATO.
- `references/chain_ssrf_to_aws_compromise.md` — SSRF → metadata → IAM → cloud.
- `references/chain_sqli_to_rce_to_lpe.md` — SQLi → RCE → local privesc.
- `references/chain_idor_to_takeover.md` — IDOR → mass assignment/token → ATO.
- `references/chain_secret_to_takeover.md` — leaked secret → pivot → takeover.
- `references/chain_subdomain_takeover_to_phishing.md` — takeover → trusted origin.

Resolve the absolute path via `${SKILL_DIR}/references/<file>`. Read only the
chain whose precondition matches what you hold; do not load all of them.

## 1. Inventory held primitives as capabilities

- `list_findings` + `list_facts` + `graph_overview`: what do you already hold?
- Model each as a **capability** with `record_capability` (`verb` + `object`, e.g.
  `steal` `session token`, `read` `internal metadata`, `spoof` `redirect`). A `held`
  capability must carry a proving `finding`/`fact`/`traffic` reference, or it is
  stored unverified and cannot satisfy a goal — so link it to the evidence you have.

## 2. Ask what each primitive unlocks

For each held capability, enumerate the next hop it makes possible:

- **XSS** -> session/steal token -> account takeover -> admin -> data/other users.
- **SSRF** -> internal metadata service -> cloud creds -> storage/other hosts.
- **exposed `.git`/source** -> secrets -> DB/API keys -> data or pivot.
- **credential reuse** -> same account on a higher-privilege surface.
- **subdomain takeover** -> serve content on a trusted origin -> phish/steal cookies.
- **CORS/redirect misconfig** -> token/code leak -> account impersonation.

Use `knowledge_lookup` (sources `attack`/`wstg`/`cwe`) to map each hop to a
technique id and to check the standard preconditions/impact — cite the id in the
resulting fact/finding.

## 3. Record the chain as a hypothesis, then test each hop

- `upsert_hypothesis` with `hypothesis` = the full chain ("XSS on X -> session steal
  -> admin on Y") and `direction` = the normalized endpoint/pattern.
- `add_intent` for each hop, `parent_ids` = the upstream fact/finding node that
  grants the primitive, `asset_ids` = the hop's target, `consumes`/`gains` = the
  capability it uses/acquires. Test the hops in dependency order.
- Close the hypothesis honestly with `close_reason` (`negative_sweep`,
  `403_cloudflare`, `state_churned`) when a hop fails; reopen only with
  `new_evidence` + `reopen_reason`.

## 4. Prove every hop with fresh evidence

- Each hop that is itself a vulnerability gets its own `report_finding` (own
  `asset_ids`, own `evidence`, own `traffic_refs` bound via `traffic_search`/
  `traffic_get`/`bind_finding_traffic`). Do not report the whole chain as one finding
  unless it is one demonstrable defect.
- Each acquired capability gets a `record_capability` (`held`, with the proving
  reference to that hop's finding/fact).
- Record intermediate state with `record_fact` (`confidence=observed`,
  `checkpoint` = remaining hops) so the graph preserves the path even if a later hop
  stalls.

## 5. Report the compound impact

When the chain is proven end-to-end, report the **escalation** as its own finding:

- `vulnclass`/`name` describe the compound outcome (e.g. "account takeover via
  stored XSS and session fixation"), `severity` = the escalated level, not the
  weakest hop.
- `evidence` narrates the hop sequence with the exact proof of each hop; list the
  hop findings/traffic ids. `confidence_rationale` states why the chain holds
  (which observation rules out the benign explanation at each hop).
- `prove_goal` only when the chain is demonstrated end-to-end; a partial chain that
  reached a goal-worthy outcome can prove that goal, but say which hops are proven.

## Discipline

- **Every hop needs its own evidence.** A chain with an unproven middle hop is a
  hypothesis, not a finding. State `Cannot confirm` for the unproven link.
- **No capability without a proving reference.** Unverified `held` capabilities are
  noise and cannot satisfy a goal.
- **Stay in scope**; escalation does not widen authorization. Do not reach a hop
  the gate has not approved.
