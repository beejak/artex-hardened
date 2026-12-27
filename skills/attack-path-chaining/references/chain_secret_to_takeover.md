# Chain: leaked secret → authenticated pivot → takeover

Turn a discovered secret (API key, token, password, `.git`/source secret, CI/CD
credential) into authenticated access and, where possible, full takeover.

## Stage 1 — confirm the secret is real and live

- A secret in a repo/source/`.git`/env is a *lead* until it authenticates. Try it
  against its service (`record_fact` for the auth result). A 401/invalid key is
  `outcome=negative`; do not report a dead credential as a finding.
- **Mask the value everywhere**; store the working secret only in the encrypted
  `task_credentials` vault.

## Stage 2 — map what the credential grants

- With the credential, enumerate the principal's identity and reachable resources
  read-only (`record_fact` per confirmed resource). For cloud keys, `sts
  get-caller-identity` first (see `chain_ssrf_to_aws_compromise.md`).
- `record_capability` (`verb=authenticate`, `object` = the service/account,
  `proving_ids` = the auth fact).

## Stage 3 — pivot to higher impact

- If the credential is for an admin/privileged account, demonstrate an
  admin-only action.
- If it unlocks a second system (DB, CI/CD, package registry, source), prove the
  next hop with fresh evidence: a package-registry key can publish a poisoned
  package (only in an authorized lab), a CI/CD secret can read build logs or
  deploy.
- `add_intent` for each pivot (`parent_ids` = the auth fact, `asset_ids` = the
  next system), and `record_capability` per acquired power.

## Report

Report the *impact* (the takeover/pivot), not the secret itself:
`report_finding` (`vulnclass=exposed_secret` or the compound outcome,
`severity` per the privilege reached) with the secret's *location* and the
authenticated proof in `evidence` (value masked). Never put the raw secret in a
finding.
