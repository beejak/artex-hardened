# Chain: IDOR → mass assignment / token forge → account takeover

Escalate an IDOR (broken object-level authorization) into a full account takeover
by turning the leaked object into a credential or privilege change.

## Stage 1 — prove the IDOR

- With account A, request account B's object by swapping the id in
  path/query/body/cookie (`user_id`, `uuid`, `account`). Prove B's data returns
  under A's session; capture the before/after (A's own object vs B's) as
  `traffic_search`/`traffic_get` and `bind_finding_traffic` `role=proof`.
- Disprove the benign explanation: confirm the object is not genuinely public and
  B is not a resource A is meant to read.
- `report_finding` (`vulnclass=idor|bola`, `severity` per data sensitivity).

## Stage 2 — find what the IDOR leaks

- The leaked object often contains a reset token, an API key, a password hash, a
  session/refresh token, or a PII set that answers security questions.
- `record_fact` for the leaked field (mask the value in the body; keep real
  secrets only in the encrypted credential vault). `record_capability`
  (`verb=read`, `object` = the leaked field, `proving_ids` = the IDOR finding).

## Stage 3 — convert the leak into a takeover

- Reset/refresh token or session: replay it (`record_fact` for authenticated
  access as B). If it is an admin object, the same replay is privilege escalation.
- Password hash: only attempt if the hash is weak and you are authorized to crack
  it; otherwise report the exposure.
- PII for security answers / mass-assignment: if the app accepts
  `role`/`is_admin`/`plan` in the update body, add the field and prove the
  privilege change (see the `post-exploitation`/`web-exploitation` guidance).

## Stage 4 — escalate and report

- If B is privileged, prove an admin-only action under B's session, then
  `record_capability` (`verb=impersonate`, `object=admin`).
- Report the compound finding once; list the IDOR finding id as `chains_from`.

## Discipline

- Use your own test accounts; do not read or harvest real users' data — mask and
  count if unavoidable. An object that is legitimately shared/public is not IDOR.
