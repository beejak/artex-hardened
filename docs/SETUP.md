# First-time setup

Step-by-step, from zero to a running panel and a first test.

## Prerequisites

- Docker Engine 24+ with the Compose v2 plugin (`docker compose`), and BuildKit
  (enabled by default in Docker 23+).
- 10 GB+ free disk (the `artex` image is ~7.5 GB).
- An LLM API key (Anthropic, OpenAI-compatible, or a local Ollama). The panel
  runs without one, but no agent task will execute until a model is configured.

## 1. Clone and configure

```bash
git clone https://github.com/beejak/artex-hardened.git
cd artex-hardened
cp .env.example .env
```

Edit `.env` and set at minimum:

```bash
POSTGRES_PASSWORD=change-me-please       # any strong password
ARTEX_RUNNER_TOKEN=change-me-too         # any strong token; panel <-> runner auth
```

Optionally set an LLM key now (or do it later in the UI):

```bash
ANTHROPIC_API_KEY=sk-ant-...
# or
OPENAI_API_KEY=sk-...
# or point at a local model:
# ARTEX_LLM_PROVIDER=ollama
# ARTEX_LLM_BASE_URL=http://host.docker.internal:11434
# ARTEX_LLM_PRIVATE_ENDPOINTS=http://host.docker.internal:11434
```

## 2. Build the images

```bash
docker compose build artex artex-runner
docker compose --profile build-only build artex-worker artex-egress-proxy
```

The first build downloads and verifies the full toolchain (nuclei, httpx,
subfinder, katana, ffuf, dalfox, sqlmap, bbot, playwright + chromium). Expect it
to take a long time. Later builds reuse the cache and are fast.

## 3. Start the stack

On **native Linux** (bare-metal or a Linux VM):

```bash
docker compose up -d
```

On **Docker Desktop (Windows/macOS) or WSL2**, layer the desktop overlay so the
agent-isolation self-test passes (it swaps host bind mounts for named volumes):

```bash
docker compose -f docker-compose.yml -f docker-compose.desktop.yml up -d
```

Check status:

```bash
docker compose -f docker-compose.yml -f docker-compose.desktop.yml ps
```

All three services should be `Up` (postgres and artex-runner `healthy`).

## 4. First login

The panel listens on `http://127.0.0.1:8787`. Print the one-time setup token:

```bash
docker compose logs artex | grep -i "setup token"
```

1. Open `http://127.0.0.1:8787/setup`.
2. Paste the setup token.
3. Set an admin username/password.

## 5. Configure a model

In the UI: **LLM Configuration** -> add your provider, model, and API key. Save.
Use the "test" button if present to confirm the model responds.

## 6. Define scope and run a first task

1. **Assets / Scope** — add the target you are authorized to test (domain, IP,
   URL). This feeds the asset graph and the scope/deny gates.
2. **New task** — give a single, concrete goal, e.g.:
   > "Enumerate the attack surface of example.com and identify low-hanging
   > vulnerabilities. Do not exploit anything that modifies data."
3. Start the task. The planner splits the goal into intents; workers run tools;
   results flow back into the asset graph and exploration graph.
4. Watch the **Intercept Approvals** queue — autonomous actions that need a human
   decision pause there.

## 7. Tear down

```bash
docker compose -f docker-compose.yml -f docker-compose.desktop.yml down
# add -v to also delete postgres/keys/data volumes
```

## Troubleshooting

| Symptom | Fix |
|---|---|
| `artex` crash-loops with "self-test failed ... /app/data" | Use the desktop overlay (step 3, WSL/Docker Desktop). |
| `No such image: artex-worker:local` on first task | Run the `--profile build-only build` step (step 2). |
| Model calls fail from the container | Set `ARTEX_LLM_PRIVATE_ENDPOINTS` for host-reachable endpoints (e.g. Ollama). |
| Setup token already used / lost | Stop the stack, delete the keys volume (`down -v`), restart; a fresh token is printed. |
