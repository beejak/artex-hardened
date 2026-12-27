# Chain: SSRF → cloud metadata → IAM credentials → cloud access

Convert a server-side request forgery into valid AWS credentials and read-only
proof of cloud access.

## Preconditions

- `hold` `ssrf` primitive (proving finding id) on an in-scope server.

## Stage 1 — confirm the SSRF originates from the server

- Find a server-side fetch you control (`url`/`uri`/`callback`/`webhook`/`image`/
  `import`/`pdf`/`svg`/`xml`, URL preview, screenshot/PDF renderer, XXE).
- Prove it fires from the *server*, not your client: point it at a per-attempt OOB
  canary (`http://<nonce>.oob`) and confirm the inbound hit with the nonce. Note
  whether it follows redirects and whether the response body is reflected
  (full-response) or blind.
- `record_fact` (`confidence=observed`, `evidence` = the OOB hit + the request).

## Stage 2 — reach the metadata service

- Target `http://169.254.169.254` (and `[fd00:ec2::254]`). If a literal-IP filter
  blocks, try decimal/hex encodings, `nip.io`, or a redirect from your host.
- IMDSv2 needs a token: `PUT /latest/api/token` with header
  `X-aws-ec2-metadata-token-ttl-seconds: 21600`, then `GET` with the token. If the
  sink cannot send the PUT/header, IMDSv2 blocks the attack — `record_fact`
  (`outcome=blocked`) and report the target as hardened, not vulnerable.
- List the role: `GET /latest/meta-data/iam/security-credentials/`.
- `record_fact` for the role name (mask any secret).

## Stage 3 — harvest IAM credentials

- `GET .../security-credentials/<role>` → `AccessKeyId`, `SecretAccessKey`,
  `Token`, `Expiration`. Also grab `/latest/dynamic/instance-identity/document`
  (account id, region) and `/latest/user-data` (bootstrap secrets).
- **Mask the secret/token in every fact/finding body**; keep the full value only in
  the encrypted task credential vault (`task_credentials`), never in a fact.

## Stage 4 — use the credentials read-only

- Confirm identity: `aws sts get-caller-identity` (export the three env vars).
- Enumerate permitted actions READ-ONLY (`aws s3 ls`, `aws iam get-user`,
  `aws ec2 describe-instances`). Prove access to ONE resource the role reaches.
- Do NOT create/modify/delete resources or touch other tenants.
- `record_fact` (`confidence=observed`, `evidence` = the `get-caller-identity` ARN +
  one authorized read) and `record_capability` (`verb=read`, `object` = the
  resource, `proving_ids` = the fact id).

## Report

`report_finding` (`vulnclass=ssrf` or the compound `cloud_credential_compromise`,
`severity=critical`, `cwe=CWE-918`) with the full stage sequence in `evidence`.
If IMDSv2 blocks, report `ssrf` at the stage actually proven, not the credential.
