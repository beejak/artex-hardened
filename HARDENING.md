# Hardening

Supply-chain hardening applied on top of `BaaRai/ARTEX`.

## What changed here

1. **`install.sh`** — removed `curl -fsSL https://get.docker.com | sh`. Docker is
   now installed from the distro's own package repos (apt on Debian-family,
   dnf/yum on RHEL-family). No remote script is executed as root from an
   unauthenticated fetch.
2. **`docker-compose.bench.yml`** — normalized the locally-built image tag
   `latest` -> `local` (cosmetic; the image is built from `Dockerfile.bench`,
   never pulled).

## Already hard (inherited from upstream, unchanged)

- Every base image pinned by `@sha256` digest (node, golang, debian, python).
- Third-party tools (nuclei, httpx, subfinder, katana, ffuf, dalfox, sqlmap,
  bbot, playwright, node) are downloaded with SHA-256 verification; the build
  fails on any mismatch.
- Agent processes run as unprivileged uid 10001 (`nologin`); setuid/setgid bits
  are stripped from the image.
- Panel service never mounts `docker.sock`; only the isolated `artex-runner`
  service does.
- No auto-update / self-update mechanism in this lineage.

## Build

```bash
git clone https://github.com/beejak/artex-hardened.git
cd artex-hardened
cp .env.example .env            # set POSTGRES_PASSWORD and ARTEX_RUNNER_TOKEN
docker compose build artex artex-runner
docker compose up -d
```

Open http://localhost:8787. The one-time setup token is printed at startup:

```bash
docker compose logs artex | grep "Setup token"
```

## Provenance / license

AGPL-3.0. Fork of `BaaRai/ARTEX` (community continuation of `Autumn-27/ARTEX`).
Original authors retain copyright. See `NOTICE`.
