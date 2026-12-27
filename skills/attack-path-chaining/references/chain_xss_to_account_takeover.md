# Chain: XSS → session theft → account takeover

Escalate a confirmed XSS into full takeover of a (test) victim account, ideally an
admin-viewed surface. Advance stage by stage; each stage's output is the next
stage's input.

## Preconditions (capabilities consumed)

- `hold` `xss_sink` on an in-scope endpoint (proving finding id).
- A `test_victim` account you control, plus (if aiming for admin) a surface an
  admin is known to view.

## Stage 1 — prove execution, not reflection

- Confirm the sink actually executes JS in a browser context. Use the `playwright`
  browser to load the page and show your payload ran (DOM node injected,
  `document.title` changed, or an OOB callback with a per-attempt `<nonce>`).
  Reflection in the response body is not execution.
- Disprove the blockers before claiming: CSP (`script-src` allowing inline/eval?),
  framework auto-escaping (React/Angular). If CSP blocks, look for an allowlisted
  origin — that may chain to a subdomain-takeover (see
  `chain_subdomain_takeover_to_phishing.md`).
- `record_fact` (`confidence=observed`, `source=tool_output`, `evidence` = the
  browser/OOB receipt with the nonce).

## Stage 2 — steal or ride the session

- Cookies not `HttpOnly`: exfil `document.cookie` to an OOB collaborator; capture
  the session/JWT/CSRF token.
- `HttpOnly`: have the script act *in-context* — read the CSRF token from the page,
  then POST an account change riding the victim's session.
- Use your own test victim only. Capture the collaborator hit (masked) or the
  in-context request via `traffic_search`/`traffic_get`, and `bind_finding_traffic`
  with `role=proof`.
- `record_fact` + `record_capability` (`verb=steal`, `object=session_token`,
  `proving_ids` = the fact/finding id).

## Stage 3 — take over the account

- Replay the stolen session (`record_fact` for the authenticated access) or use the
  in-context foothold to change email/password (and disable MFA if reachable).
  Make the change benign and reversible.
- `report_finding` (`vulnclass=account_takeover`, `severity` per the victim
  privilege) with the before/after access as evidence.

## Stage 4 — escalate if the sink is admin-viewed

- If stored XSS lands in an admin-viewed field (support ticket, user list, log
  viewer), aim the same primitive at an admin session. Demonstrate only with your
  own accounts.

## Report

Report the chain as one `report_finding` (`severity=high`, `vulnclass` = the
compound outcome) whose `evidence` lists each stage's proof id in order. State
`chains_from` as the prerequisite finding id in `confidence_rationale`. If a stage
is unproven, report only up to the last proven stage.
