# Build log & provenance

This document records what was done to reach a clean, reproducible, locally-built
ARTEX image, and where this repository came from.

## Provenance

```
Autumn-27/ARTEX   original author, AGPL-3.0, withdrawn October 2026 (closed-source pivot)
      └─ BaaRai/ARTEX   community continuation, AGPL-3.0, v0.7.1
            └─ beejak/artex-hardened   this repo (supply-chain-hardened fork)
```

- License retained: **AGPL-3.0** (`LICENSE`).
- Attribution retained: `NOTICE`, plus full upstream commit history in git.
- The original authors (Autumn-27, BaaRai, and contributors) retain copyright.

## What was done

### 1. Fork & hardening (committed)

- Removed `curl -fsSL https://get.docker.com | sh` from `install.sh`. Docker is
  now installed from the distro's own package repos (apt / dnf / yum). No remote
  script is executed as root.
- Normalized `docker-compose.bench.yml` local image tag `latest` -> `local`.
- Kept upstream's already-strong supply-chain posture:
  - every base image pinned by `@sha256` (node, golang, debian, python)
  - third-party tools (nuclei, httpx, subfinder, katana, ffuf, dalfox, sqlmap,
    bbot, playwright, node) downloaded with SHA-256 verification; build fails on mismatch
  - agent runs as unprivileged uid 10001 (`nologin`); setuid/setgid stripped
  - panel never mounts `docker.sock`; only the isolated `artex-runner` does

### 2. Side-by-side audit vs RuoJi6 (research, not committed)

- Verified `RuoJi6/ARTEX` lineage: a genuine co-developer of the original repo
  (original `Autumn-27` commit hashes survive in its history), not a fake re-upload.
- Confirmed no known backdoor signature (`verifyCaptcha`, `sh -c` root shell,
  `tomicdd`/`congdonglinux` images) in either BaaRai or RuoJi6 source.
- Key differentiator: BaaRai builds from source; RuoJi6 pulls a prebuilt
  `ruoji6/artex:latest` image + mounts `docker.sock`. BaaRai chosen as base.

### 3. Local image build

```bash
docker compose build artex artex-runner
docker compose --profile build-only build artex-worker artex-egress-proxy
```

- `artex:local` — 7.54 GB (2.04 GB compressed). Includes nuclei (13,899 baked
  templates), httpx, subfinder, katana, ffuf, dalfox, sqlmap, bbot (142 modules),
  playwright + chromium, plus the Go control plane and embedded Next.js UI.
- `artex-runner:local` — 145 MB.
- `artex-worker:local`, `artex-egress-proxy:local` — per-task agent sandbox images.

Note: first build hit a Docker Desktop containerd `lease does not exist` error at
the final export step. Retry with warm cache re-exported successfully. This is a
Docker Desktop containerd-snapshotter issue, not a code defect.

### 4. Smoke test

```bash
docker compose -f docker-compose.yml -f docker-compose.desktop.yml up -d
```

- postgres + artex-runner healthy, artex panel up.
- Isolation self-test passed.
- Panel listening on `127.0.0.1:8787`, setup token printed to logs.

## Image digests (local build)

| Image | Digest |
|---|---|
| `artex:local` | `sha256:e1830600539063c387ff441c20ac66c91aa018e0b0ead437779918c00979992b` |
| `artex-runner:local` | `sha256:482358a7d05746d4b55c4359e24c8147c5ddbdad778ba3add13f7842b25bee01` |
