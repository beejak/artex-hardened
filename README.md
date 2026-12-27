# artex-hardened

A **supply-chain-hardened** fork of [ARTEX](https://github.com/BaaRai/ARTEX) — a
self-hosted, LLM-driven autonomous penetration-testing platform (Go + Next.js +
PostgreSQL).

ARTEX is not a chat wrapper around a scanner. A planner splits a goal into
intents, workers run real tools, and results are written back into two linked
graphs — an **asset graph** (*what exists*) and an **exploration graph** (*what
was tried*) — with every finding bound to the captured request/response that
proves it.

```
Autumn-27/ARTEX   original author, AGPL-3.0, withdrawn October 2026
      └─ BaaRai/ARTEX   community continuation, AGPL-3.0, v0.7.1
            └─ beejak/artex-hardened   this repo (hardened)
```

> **Authorized use only.** This is a penetration-testing tool. Use it only
> against systems you own or have explicit written authorization to test.

---

## What "hardened" means here

- Removed `curl -fsSL https://get.docker.com | sh` from `install.sh`. Docker is
  installed from the distro's own package repos (apt / dnf / yum). No remote
  script is executed as root.
- Every base image pinned by `@sha256` (node, golang, debian, python).
- Third-party tools (nuclei, httpx, subfinder, katana, ffuf, dalfox, sqlmap,
  bbot, playwright, node) downloaded with SHA-256 verification; the build fails
  on any mismatch.
- Agent processes run as unprivileged uid 10001 (`nologin`); setuid/setgid bits
  stripped from the image.
- The panel never mounts `docker.sock`; only the isolated `artex-runner` does.
- No auto-update / self-update mechanism in this lineage.

Full details: [`HARDENING.md`](HARDENING.md) and [`BUILD.md`](BUILD.md).

## Documentation

| Doc | What it covers |
|---|---|
| [`docs/SETUP.md`](docs/SETUP.md) | First-time setup, step by step, from zero to first task |
| [`docs/SYSTEM-DESIGN.md`](docs/SYSTEM-DESIGN.md) | Architecture, network, and sequence diagrams; trust boundaries |
| [`docs/USAGE.md`](docs/USAGE.md) | Offensive (authorized testing) and defensive (detection, purple-team) use |
| [`docs/PROMPTS.md`](docs/PROMPTS.md) | Curated planner-goal prompt library for recon, web/API testing, code audit, findings chaining |
| [`docs/ARSENAL.md`](docs/ARSENAL.md) | Arsenal-kit integration: skills, custom tools, MCP presets, stealth/decoy OPSEC, C2 + redirector |
| [`BUILD.md`](BUILD.md) | Provenance, build log, image digests |
| [`HARDENING.md`](HARDENING.md) | Exactly what was hardened and why |
| [`NOTICE`](NOTICE) | License + attribution |

## Arsenal kit

Cherry-picked from `JoasASantos/artex-arsenal-kit` into the platform, all
**authorized-use-only** and disabled-by-default where it drives external tooling:

- **11 skills** — post-exploitation, attack-path chaining, CVE research, web
  exploitation, decoy/honeypot detection, stealth, C2 and redirector operations.
- **20 custom tools** — recon/scan, web/injection probes, JWT, utilities, and the
  `decoy_detect` OPSEC scanner.
- **10 MCP presets** — reverse-engineering bridges (rea, IDA, radare2, Binary Ninja,
  Frida, Burp, Metasploit) plus C2-adapters and redirector.
- **Stealth + OPSEC** — `stealth`/`quiet`/`balanced`/`aggressive` noise profiles,
  opt-in assessment label, decoy/honeypot detection.
- **C2 adapters + redirector** — dependency-free Sliver/Adaptix/CobaltStrike/generic
  adapters and a scope-enforced execution/traffic hop (direct + reverse tunnel).

Details: [`docs/ARSENAL.md`](docs/ARSENAL.md).

## Quick start

```bash
git clone https://github.com/beejak/artex-hardened.git
cd artex-hardened
cp .env.example .env          # set POSTGRES_PASSWORD and ARTEX_RUNNER_TOKEN
docker compose build artex artex-runner
docker compose --profile build-only build artex-worker artex-egress-proxy
docker compose up -d          # Docker Desktop/WSL2: add -f docker-compose.desktop.yml
```

Open `http://127.0.0.1:8787`, then:

```bash
docker compose logs artex | grep -i "setup token"
```

Full walkthrough: [`docs/SETUP.md`](docs/SETUP.md).

## Images

| Image | Purpose | Approx. size |
|---|---|---|
| `artex:local` | Control plane + embedded UI + full recon/exploit toolchain | 7.5 GB |
| `artex-runner:local` | Sandbox orchestrator (only service that mounts `docker.sock`) | 145 MB |
| `artex-worker:local` | Per-task agent sandbox | 433 MB |
| `artex-egress-proxy:local` | Per-task egress proxy (traffic audit) | 136 MB |

## Prebuilt images (GHCR)

Skip the build and pull the published images from GitHub Container Registry:

```bash
docker pull ghcr.io/beejak/artex-hardened:dev
docker pull ghcr.io/beejak/artex-hardened-runner:dev
docker pull ghcr.io/beejak/artex-hardened-worker:dev
docker pull ghcr.io/beejak/artex-hardened-egress-proxy:dev
```

| Image | Digest |
|---|---|
| `ghcr.io/beejak/artex-hardened:dev` | `sha256:e1830600539063c387ff441c20ac66c91aa018e0b0ead437779918c00979992b` |
| `ghcr.io/beejak/artex-hardened-runner:dev` | `sha256:482358a7d05746d4b55c4359e24c8147c5ddbdad778ba3add13f7842b25bee01` |
| `ghcr.io/beejak/artex-hardened-worker:dev` | `sha256:5243ed4b48ae2b8520bad543229cca14f402ba5922ccaaa11274a55d7a36331c` |
| `ghcr.io/beejak/artex-hardened-egress-proxy:dev` | `sha256:79eb5352c1c1ba47904cb79191cc2d34e9d0d22e7c8ea6caf3aa409f57566a49` |

## Security

- Report vulnerabilities responsibly (see the upstream `SECURITY.md` for the
  disclosure model).
- Re-verify image digests after any rebuild; the build is reproducible from
  source.

## License

[AGPL-3.0](LICENSE). Fork of `BaaRai/ARTEX` (continuation of `Autumn-27/ARTEX`).
Original authors retain copyright — see [`NOTICE`](NOTICE).
