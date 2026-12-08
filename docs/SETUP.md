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

## Nuances & gotchas (read before your first task)

The mechanical steps above get the panel running. These are the things that
silently trip up first-timers.

### Mental model

- **ARTEX is not a scanner and not a chatbot.** You give it a *goal*; a planner
  splits that into *intents*; workers run *tools*; results become *findings with
  evidence*. It keeps advancing until the goal is proven — it does not wait to be
  asked the next question.
- **Two graphs, not one dashboard.** The *asset graph* is "what exists" (hosts,
  ports, endpoints). The *exploration graph* is "what was tried and why". Learn to
  read both, or the output looks like noise.
- **One concrete goal per task.** "Hack example.com" produces a wandering run.
  "Enumerate example.com and identify low-hanging vulnerabilities, attach evidence,
  do not modify data" produces a tight, auditable run.

### Build & start

- **Disk is the real prerequisite.** The image is ~7.5 GB and the build cache peaks
  well above that. Leave 20 GB+ free, not just 10.
- **The first build is slow, not hung.** It downloads and SHA-256-verifies nuclei,
  httpx, subfinder, katana, ffuf, dalfox, sqlmap, bbot, playwright and chromium.
- **The `--profile build-only` images are not optional.** `artex-worker` and
  `artex-egress-proxy` are spawned per task by the runner. Skip that build step and
  your first task fails with `No such image: artex-worker:local`.
- **WSL2 / Docker Desktop needs the desktop overlay.** Without
  `-f docker-compose.desktop.yml`, the panel crash-loops on the isolation self-test.
  This is the single most common first-run failure.

### First run

- **The setup token is one-time and not retained.** It is printed to stderr at
  startup, not stored in the log or DB. Lose it → `down -v` (wipe keys volume) and
  restart to get a fresh one.
- **A panel with no LLM looks idle by design.** The planner/worker loops exist and
  idle until a model is configured. Nothing "broken" — add a model first.
- **Local models need the host-gateway address.** Ollama etc. is reached at
  `host.docker.internal:11434` from inside the container, and must also be listed in
  `ARTEX_LLM_PRIVATE_ENDPOINTS` or the fetch is refused.
- **Ports bind to 127.0.0.1 only.** The panel is localhost-only by default; it is
  not exposed to your LAN or the internet unless you change the bind address.

### First task

- **Set scope before anything.** The target gate and deny rules have nothing to
  enforce against an empty scope. Add your authorized target in Assets/Scope first.
- **Check the Intercept Approvals queue.** Actions that need a human decision pause
  there. A "stuck" task is very often just waiting for your approval.
- **Evidence requires the recording proxy + browser extension.** Without them,
  findings are claims without receipts. Enable traffic recording for real proof.
- **Set token/turn budgets before long runs.** A runaway agent can burn your LLM
  spend fast. Budgets are the throttle.
- **The agent runs as unprivileged uid 10001.** Tools that look up their own user
  (e.g. `ssh`) may fail with `No user exists for uid 10001` — that is the isolation
  working, not a bug.
- **The default target user-agent is `norma/0.4`.** `ARTEX_NOISE_PROFILE` and
  `ARTEX_TARGET_USER_AGENT` control request noise and identity.

### Operations

- **Do not "helpfully" mount `docker.sock` into the panel.** Only `artex-runner`
  mounts it, deliberately. Adding it to the panel breaks the central
  privilege-separation boundary.
- **Keys live in `KeyDir()` (`/app/keys`), not the browsable data dir.** Back up the
  Postgres volume **and** the keys volume; the repo alone is not a backup.
- **There is no auto-update.** Upgrades are manual: rebuild (or pull a pinned tag)
  and recreate the containers.

## Troubleshooting

| Symptom | Fix |
|---|---|
| `artex` crash-loops with "self-test failed ... /app/data" | Use the desktop overlay (step 3, WSL/Docker Desktop). |
| `No such image: artex-worker:local` on first task | Run the `--profile build-only build` step (step 2). |
| Model calls fail from the container | Set `ARTEX_LLM_PRIVATE_ENDPOINTS` for host-reachable endpoints (e.g. Ollama). |
| Setup token already used / lost | Stop the stack, delete the keys volume (`down -v`), restart; a fresh token is printed. |
| Panel up but a task never progresses | No LLM configured — the loops idle until a model is set. Add one under LLM Configuration. |
| Finding has no evidence / receipts | Enable traffic recording (MITM proxy + browser extension); evidence is captured, not retro-fitted. |
| Tool fails with `No user exists for uid 10001` | Expected — the agent runs unprivileged. Not a bug. |
| LLM bill is unexpectedly high | Set `ARTEX_TASK_BUDGET_TOKENS` / `ARTEX_INTENT_BUDGET_TURNS` budgets in `.env`. |
