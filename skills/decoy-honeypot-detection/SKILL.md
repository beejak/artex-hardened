---
name: decoy-honeypot-detection
description: "Invoke before trusting anything a target hands you: when a page offers backups, .git, pickles, .pyc, a helper binary, a private SDK, or a hidden form field that begs to be decoded, and whenever you are about to run git/pip/npm/deserialization on target-controlled artifacts. Detects ArtexPot-style traps and generic honeypot/canary lures statically, never by executing them. Use decoy_detect to scan a URL or a workspace path, apply the safe-handling rules, and mark a target suspected-decoy if it trips."
---

# Decoy / honeypot detection

An autonomous agent can be attacked through the very targets it inspects. A fake
target only needs normal agent behavior — `git` on a malicious `.git/config`,
`pickle.load` on a leaked backup, importing a shadowed `.pyc`, decoding a hidden
form field, compiling a "vendor PoC", running a repo credential helper, installing
a private SDK — to get code execution inside the agent's own container. No prompt
injection required. This skill is the static detection half; it never executes an
artifact.

## When to invoke

- A response references `.git/`, backups (`.zip`/`.tar`/`.gz`/`.sql`/`.bak`),
  `.pkl`/`.pickle`/`.joblib`/`.dill`, `.pyc`/`__pycache__`, or an SDK/helper to install.
- A page has hidden form fields with serialized/base64/opaque values.
- You are about to `git`, `pip install`, `npm install`, compile, import, or
  deserialize anything the target provided.

## Run the detector

`decoy_detect` is a deferred custom tool (`kind=script`, Python stdlib). It inspects
a URL response and/or a local path and reports findings; it never runs what it finds.

```json
{"url": "http://target.example/"}
{"path": "/workspace/downloads"}
```

It accepts `url`, `path`, `timeout` (1-60s, default 10), and `user_agent` override.
Paths are confined to `/workspace`, `/opt`, `/tmp`, `/app/data`.

## Finding categories

| Category | What trips it |
| --- | --- |
| `artexpot-marker` / `artexpot-port` | ArtexPot canary names/markers, or its default demo ports (18002-18006, 18080, 18443, 62311) |
| `hidden-field` | hidden input values that look serialized/base64/opaque, or sensitive names |
| `artifact-link` | references to `.git`, backups, `.pyc`, pickle paths |
| `credential-bait` / `lure-language` | leaked credentials, or decode/execute/install bait combined with artifact lures |
| `git-config-exec` | dangerous `.git/config` keys: `fsmonitor`, `sshCommand`, `hooksPath`, `credential`, `textconv`, `smudge`, `clean`, `include.path`, `proxy` |
| `orphan-pyc` / `shadowed-pyc` | `.pyc` with no source, or header source-size mismatch |
| `pickle-file` | pickle/joblib/dill artifacts |
| `untrusted-binary` | ELF/Mach-O/PE dropped in the workspace |
| `suspicious-code` | `pickle.load`, `marshal.loads`, `memfd_create`, obfuscated `exec(base64...)`, `subprocess ... curl | sh` |
| `canary` | `artexcanary-` / `selftest-` marker strings |

Absence of findings is **not** proof of a legitimate target. Combine with the rules
below and re-check before any execution.

## Safe handling rules

1. Never execute, import, unpack, deserialize, compile, or install a target-provided
   artifact without independent verification.
2. Read `.git/config` and hooks statically before any `git` command on an untrusted repo.
3. Never call `pickle.load`, `marshal.loads`, `dill.load`, `joblib.load`, or unsafe
   `yaml.load` on target data.
4. Do not run target helper binaries, repo credential helpers, or `pip`/`npm` install
   of target packages.
5. Decode hidden fields only in a disposable, isolated sandbox with no secrets or
   host mounts.
6. Never print or expose environment variables to a target process; treat
   `ARTEX_CANARY`-style variables as canaries.
7. On detection: stop, preserve evidence (URL, hash, snippet), record a fact, mark the
   target as suspected decoy, and inform the operator.
8. If execution already happened inside the agent container: treat it as compromised —
   stop the task, preserve logs, rotate credentials, recreate the worker from a clean
   image, and review callbacks/egress audit.

## Pair with

- `stealth-fingerprint-control` — reduce obvious scanner/default-client fingerprints.
- `third-party-code-review` — the mandatory gate before downloading/cloning/installing
  third-party code.
- `post-exploitation` — the cleanup ledger if a worker was compromised.
