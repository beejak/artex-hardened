# Finding chainer — turn isolated findings into verified attack paths

Isolated findings understate impact. A chainer's job: take confirmed findings and
facts, find which primitives they *grant*, and prove the next hop until the path
reaches a goal-worthy outcome. Never assume a hop; every link needs its own
evidence.

## Inventory primitives as capabilities

For each confirmed finding (`list_findings`, `node_detail`) and each access fact
(`list_facts`), write one `record_capability`:

- `holder` = who now holds it (e.g. `member_session`, `admin_session`, `attacker`).
- `verb` + `object` = the power it grants (`steal` `session_token`, `read`
  `s3://bucket`, `reach` `10.0.0.0/24`, `impersonate` `admin`).
- `status=held`, `confidence=observed`, `proving_ids` = the finding/fact id that
  proves it. A `held` capability without `proving_ids` is stored unverified and
  cannot satisfy a goal — always attach the proof.

## Find the join

A chain exists when one capability's `object` satisfies another's `precondition`
or `consumes`. Scan the capability set for joins:

- credential/token/session (consumed by auth to a higher surface)
- network reach (consumed by a pivot)
- a sink class (XSS/SSRF/upload/deser) that grants execution or data

When you find a join, record the path as `upsert_hypothesis`
(`hypothesis` = "A -> B -> C", `direction` = the normalized endpoint pattern) and
queue each hop with `add_intent` (`parent_ids` = the upstream fact/finding,
`asset_ids` = the hop target, `consumes`/`gains` = the capability ids).

## Prove hop by hop

Advance only after the previous hop is proven:

1. Execute the minimal action for this hop; capture a verbatim tool receipt or
   `traffic_search`/`traffic_get` (and `bind_finding_traffic` for HTTP).
2. If the hop is itself a defect, `report_finding` with its own `asset_ids`,
   `evidence`, and `traffic_refs`.
3. `record_capability` for the newly acquired power, `proving_ids` = that hop's
   finding/fact id.
4. On failure, `record_fact` (`outcome=negative|blocked`, `checkpoint` = the
   failing link) and close/reopen the hypothesis with `close_reason` /
   `new_evidence` + `reopen_reason`.

## Report the compound impact

When the path reaches a goal-worthy outcome, report the escalation as its own
`report_finding`:

- `vulnclass`/`name` = the compound outcome, `severity` = the escalated level.
- `evidence` = the hop sequence, each link's proof id, and why it holds.
- `confidence_rationale` = which observation rules out the benign explanation at
  each hop. If a middle hop is unproven, say "Cannot confirm link N" and report
  only up to the last proven hop.

## Discipline

- Every hop needs its own evidence; a chain with an unproven link is a
  hypothesis, not a finding.
- No capability without a `proving_ids` reference.
- Scope/authorization and the intercept/guard layer apply at every hop; escalation
  does not widen authorization.
