---
name: stealth-fingerprint-control
description: "Invoke to reduce obvious tool/default-client fingerprints in platform HTTP traffic during an authorized engagement: pick a noise profile (off/stealth/quiet/balanced/aggressive), set a realistic ARTEX_TARGET_USER_AGENT, opt out of the ARTEX-Assessment wire label, and override scanner-specific User-Agents. It reduces obvious signatures; it is not anonymity and does not bypass scope, authorization, or egress controls."
---

# Stealth and fingerprint control

This skill reduces obvious scanner/default-client fingerprints in platform-owned
requests. It does **not** provide anonymity, and it never bypasses scope,
authorization, target-gate, or egress controls. TLS handshake (JA3/JA4), TCP/IP
stack, egress IP, timing, and browser fingerprints remain observable.

## Noise profiles

Set `ARTEX_NOISE_PROFILE` (or the `noise_profile` setting; `SetProfile` changes it
at runtime). `off` (default) is a strict passthrough.

| Profile | RPS | Burst | Max/host | Max global | Jitter | Use |
| --- | --- | --- | --- | --- | --- | --- |
| `stealth` | 1 | 2 | 1 | 4 | 1.0 | decoy/honeypot-aware, lowest-and-slowest |
| `quiet` | 2 | 4 | 1 | 8 | 0.5 | conservative pacing |
| `balanced` | 5 | 10 | 2 | 16 | 0.2 | default for most authorized work |
| `aggressive` | 20 | 40 | 4 | 32 | 0.1 | fast breadth, noisy |

```dotenv
ARTEX_NOISE_PROFILE=quiet
ARTEX_TARGET_USER_AGENT=Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36
```

- `ARTEX_TARGET_USER_AGENT` gives requests without an explicit `User-Agent` a
  realistic browser identity (applied for any profile other than `off`).
- Prefer `stealth`/`quiet`/`balanced`; add delay/jitter for noisy scanners, keep
  concurrency low, and avoid bursty fuzzing that trips WAF signatures.
- Route authorized traffic through the configured recording/egress proxy and honor
  task DNS/scope. Rotate egress only within authorized infrastructure; never route
  around a platform denial.

## Remove the ARTEX-Assessment wire label

The assessment label is opt-in: it appears only when `task_user_agents` /
`assessment_identification` is configured in `config.json`. On listed origins, the
platform sets `User-Agent: ARTEX-Assessment/1.0 (engagement=<ref>)` (see
`config/task_user_agents.go` and `intercept/assessment_identification.go`).

- Do **not** configure `task_user_agents` or `assessment_identification` unless the
  program explicitly requires an assessment label.
- Keep engagement names, ticket IDs, organization names, and personal identifiers
  out of headers, payloads, file names, and User-Agents.
- Review exported HARs, task archives, and screenshots before sharing; they can carry
  identifying hostnames, cookies, and timestamps.

## Tool-specific User-Agent overrides

| Tool | Default signature | Override |
| --- | --- | --- |
| curl | `curl/<version>` | `-A "<realistic UA>"` or `-H "User-Agent: ..."` |
| httpx | projectdiscovery UA | `-H "User-Agent: <ua>"` |
| nuclei | nuclei UA | `-H "User-Agent: <ua>" -duc` |
| ffuf | default UA | `-H "User-Agent: <ua>"`, `-rate` limit |
| sqlmap | sqlmap UA | `--user-agent "<ua>"` |
| bbot | bbot UA | custom UA; prefer passive mode when scanners are banned |
| browser | `HeadlessChrome` marker | shared browser with consistent locale/timezone/viewport |

The shipped custom tools (`tls_inspect`, `ssti_probe`, `xss_reflection_check`,
`open_redirect_check`, `cors_check`, `graphql_introspect`, `secret_scan`, etc.)
default to the realistic Chrome User-Agent and accept a `user_agent` parameter.

## Honest limitations

- TLS handshake (JA3/JA4), TCP/IP stack behavior, egress IP, timing patterns, and
  browser fingerprints remain observable.
- HTTP header order and protocol details can still differ from a real browser.
- Fingerprint removal reduces obvious default signatures; it does not make traffic
  anonymous or hide authorization metadata at the network layer.
- Report residual fingerprints and detection opportunities in findings; do not claim
  invisibility.

## Verification

1. Send requests to an authorized local receiver (or lab target) and inspect exact
   headers: `User-Agent`, `Accept`, `Accept-Language`, `Referer`, cookies, custom headers.
2. Confirm no `ARTEX-Assessment` label and no scanner-specific header or version banner.
3. Re-run the platform audit and confirm no warnings.

## Pair with

- `decoy-honeypot-detection` — detect ArtexPot-style traps before touching artifacts.
- `third-party-code-review` — gate on downloaded/cloned/installed code.
