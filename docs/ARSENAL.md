# Arsenal kit integration

This fork cherry-picks a subset of the
[`JoasASantos/artex-arsenal-kit`](https://github.com/JoasASantos/artex-arsenal-kit)
into the platform as native, **authorized-use-only** capability: skills, shipped
custom tools, MCP presets, stealth/decoy OPSEC, C2 adapters, and a redirector.
Everything is defensive in posture against the agent's own exposure (scope, audit,
secrets, decoy detection) and is disabled-by-default where it drives external
tooling.

> **Authorized use only.** Every skill, tool, MCP bridge, C2 adapter and
> redirector in this tree is for engagements you own or have written
> authorization to test. None of it bypasses the platform's scope, target-gate,
> approval or egress controls.

## Skills

11 shipped skills added on top of the existing set. Each is discoverable by the
planner/worker and self-documents in `skills/<name>/SKILL.md`.

| Skill | Purpose |
|---|---|
| `post-exploitation` | Post-exploit chaining, persistence review, cleanup ledger |
| `attack-path-chaining` | Chain findings into attack paths |
| `blast-radius` | Impact/blast-radius analysis of a finding |
| `cve-research-fingerprint` | Fingerprint → CPE → NVD/KEV/EPSS → reachability → validate |
| `web-exploitation` | SQLi/SSTI/XSS/upload/LFI-RFI/deser/cmd-inj/CRLF/smuggling/open-redirect/CORS/takeover/cache-poisoning |
| `vulnerability-playbooks` | ~30-class index: vuln class + detection + owning skill |
| `recon-toolkit` | Index of the shipped recon tools + Bash fallback for nmap/nuclei/httpx/etc. |
| `decoy-honeypot-detection` | ArtexPot/honeypot/canary detection, static-only, safe-handling rules |
| `stealth-fingerprint-control` | Noise profiles, `ARTEX_TARGET_USER_AGENT`, assessment-label opt-out, scanner UA overrides |
| `c2-operations` | Sliver/Adaptix/CobaltStrike operations, audit + cleanup |
| `redirector-operations` | Direct + reverse-tunnel redirector usage, scope + token saving |

## Custom tools

20 shipped custom tools under `customtools/` (`kind=script`, Python stdlib,
stdin-JSON + `TOOL_*` env contract). They are embedded with `//go:embed` and
seeded first-insert-only at startup (`customtools/seed.go` +
`server/customtool.go`). Each accepts a `user_agent` override and defaults to a
realistic browser UA.

- **Recon/scan:** `tls_inspect`, `robots_sitemap`, `secret_scan`,
  `tech_fingerprint`, `cve_lookup`, `subdomain_takeover_check`, `dns_axfr_check`,
  `s3_bucket_check`, `cors_check`, `graphql_introspect`, `wordlist_inventory`.
- **Web/injection probes:** `ssti_probe`, `xss_reflection_check`,
  `open_redirect_check`.
- **JWT:** `jwt_decode`, `jwt_alg_none`, `jwt_crack`.
- **Utilities:** `hash_identify`, `payload_encode`.
- **OPSEC:** `decoy_detect` (ArtexPot/honeypot/canary scanner; never executes
  artifacts).

## MCP presets

10 presets seeded disabled-by-default (`db/mcp_presets.go`, `ON CONFLICT DO
NOTHING` so operator edits survive restarts). Enable one from System → MCP after
installing the matching server/runner and supplying any token.

**Reverse engineering / tooling bridges:**

| Preset | Transport | Command / URL |
|---|---|---|
| `rea` | stdio | `/usr/local/bin/rea-task mcp` |
| `ida-pro-mcp` | stdio | `ida-pro-mcp` |
| `radare2-mcp` | stdio | `r2mcp` |
| `binaryninja-mcp` | stdio | `binaryninja-mcp` |
| `frida-mcp` | stdio | `frida-mcp` |
| `burp-mcp` | sse | `http://host.docker.internal:9876/sse` |
| `metasploit-mcp` | stdio | `msf-mcp` |

**C2 + redirector (see below):**

| Preset | Transport | Command / URL |
|---|---|---|
| `c2-adapters` | stdio | `python3 /opt/artex-c2/c2_mcp_server.py` |
| `redirector` | http | `http://host.docker.internal:8790/mcp` |
| `redirector-relay` | http | `http://host.docker.internal:8791/mcp` |

`redirector`/`redirector-relay` carry an `Authorization: Bearer <token>`
placeholder; fill it in before enabling.

## Stealth and decoy OPSEC

- **Noise profiles** (`ARTEX_NOISE_PROFILE`): `off` (strict passthrough),
  `stealth` (1 rps / 1 per-host), `quiet`, `balanced`, `aggressive`. All non-`off`
  profiles apply `ARTEX_TARGET_USER_AGENT` to requests without an explicit UA.
- **Assessment label is opt-in**: the `ARTEX-Assessment/1.0` wire label appears
  only when `task_user_agents` / `assessment_identification` is configured in
  `config.json`. Leave it unset to omit the label.
- **Decoy/honeypot detection**: `decoy_detect` scans URLs and workspace paths for
  ArtexPot-style traps (`git config` exec keys, pickles, `.pyc`, hidden serialized
  fields, untrusted binaries, canaries) without executing anything.

Honest limitations: TLS/JA3/JA4, TCP/IP stack, egress IP and timing remain
observable; fingerprint removal reduces obvious signatures, it is not anonymity.

## C2 adapters (`c2/`)

Dependency-free (Python stdlib) adapter layer + MCP bridge for common frameworks,
all with input validation, secret masking and an audit JSONL ledger:

- `sliver` — drives `sliver-client` via resource scripts.
- `adaptix` / `cobaltstrike` / `generic_http` — HTTP REST or configurable CLI.

`c2_adapter.py` is the CLI (`status`, `sessions`, `listeners`, `execute`, `upload`,
`download`, `generate`, `kill`); `c2_mcp_server.py` is the stdio MCP server. Config
templates use `${ENV_VAR}` placeholders — never store tokens in config files.

## Redirector (`redirector/`)

An execution + traffic hop that sits in front of the target so target traffic and
tooling run near the target while the platform stays on its own network.

- **Direct mode** — `agent.py` exposes `/mcp` (Streamable HTTP MCP) and `/v1/*`
  with Bearer auth, scope enforcement (`scope_domains`/`scope_cidrs`), a command
  allowlist, server-side output filtering, and an audit JSONL.
- **Reverse mode** — `relay.py` near the platform + `agent.py` in reverse long-poll
  mode (no inbound port).
- **Tools**: `redirector_status`, `redirector_exec`, `redirector_http`,
  `redirector_tcp`, `redirector_dns` (via `mcp_proto.py` / `mcp_bridge.py`).

Full guide: [`../redirector/README.md`](../redirector/README.md) and
[`REDIRECTOR.md`](REDIRECTOR.md).
