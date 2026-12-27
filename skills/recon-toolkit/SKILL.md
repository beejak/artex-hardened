---
name: recon-toolkit
description: "Invoke to discover and drive the shipped recon/scan custom tools (tech_fingerprint, cve_lookup, tls_inspect, jwt_decode/alg_none/crack, ssti_probe, xss_reflection_check, open_redirect_check, cors_check, subdomain_takeover_check, dns_axfr_check, s3_bucket_check, graphql_introspect, secret_scan, payload_encode, hash_identify, robots_sitemap, wordlist_inventory). They are deferred custom tools: names appear in the deferred block, schemas unlock on call. Use them instead of hand-rolled Bash for these probes."
---

# Recon / scan toolkit

The platform ships 19 custom tools (Python stdlib, `kind=script`). All are `deferred`,
so their schemas are withheld from the prompt until invoked; call one by name and it
unlocks. Each is read-only or a single-probe check — no scanner daemons, no installs.

## Fingerprint & CVE

| Tool | Use |
|---|---|
| `tech_fingerprint` | fetch a URL → server/framework/CMS/CDN hints, versions, CPE candidates, CVE search queries |
| `cve_lookup` | NVD 2.0 by `keyword`/`cve`/`cpe`, or offline JSON via `data_file` |

See `cve-research-fingerprint` skill for the full fingerprint → CPE → reachability workflow.

## TLS & DNS

| Tool | Use |
|---|---|
| `tls_inspect` | certificate chain, expiry, SANs, protocol/cipher, TLS version |
| `dns_axfr_check` | discover NS then attempt a zone transfer (`dig`); reports success/refusal |

## JWT

| Tool | Use |
|---|---|
| `jwt_decode` | decode header/payload/claims, flag `alg:none` and expiry |
| `jwt_alg_none` | forge a token with a stripped signature and replay it |
| `jwt_crack` | offline HMAC secret check against a built-in common list or a `/opt/wordlists`/`/workspace/wordlists` file |

See `api-security` skill for the full JWT/OAuth phase checklist.

## Web probes

| Tool | Use |
|---|---|
| `ssti_probe` | detect template injection via engine math markers |
| `xss_reflection_check` | confirm a payload reflects in the response |
| `open_redirect_check` | confirm a redirect param accepts an external origin |
| `cors_check` | confirm a reflected origin with credentials |
| `subdomain_takeover_check` | detect dangling CNAMEs to unclaimed providers |
| `graphql_introspect` | introspect a GraphQL endpoint (three tiers) |

See `web-exploitation` (injection/client-side) and `api-security` (GraphQL/CORS/auth) for the full checklists.

## Cloud & secrets

| Tool | Use |
|---|---|
| `s3_bucket_check` | probe a bucket name for public list/read/write (read-only probe) |
| `secret_scan` | scan `/workspace` files for cloud keys/tokens/private keys, **masked** output |

A discovered secret is a lead: confirm it authenticates, mask it in facts, and store the
working value only in `task_credentials` (see `attack-path-chaining` `chain_secret_to_takeover.md`).

## Utility

| Tool | Use |
|---|---|
| `payload_encode` | URL/base64/hex/html encode a payload |
| `hash_identify` | identify a hash format by length/prefix |
| `robots_sitemap` | fetch robots.txt + sitemap.xml |
| `wordlist_inventory` | list bundled wordlists under `/opt/wordlists` + `/workspace/wordlists` with sizes/line counts |

## What stays as Bash

The following are deliberately NOT custom tools — the existing Bash tool + bundled
binaries/wordlists already cover them, and a wrapper would only add indirection:

- `nmap`, `nuclei`, `httpx`, `subfinder`, `ffuf`, `sqlmap`, `whois`, `dig`/`nslookup`.

Call those directly with Bash; use the table above only for the probes that have no
clean one-liner (JWT forgery, SSTI detection, secret masking, CPE→CVE mapping).

## Discipline

- Every tool is a probe, not a finding. Confirm the result and `record_fact`
  (`confidence=observed`) before `report_finding`.
- Tools that read files (`secret_scan`, `jwt_crack`, `wordlist_inventory`) are
  path-confined to `/workspace`, `/opt`, `/tmp`, `/app/data`; do not point them outside.
- A tool whose output is "refused/failed/not found" is a negative result — record it as
  such, do not dress it up as a vulnerability.
