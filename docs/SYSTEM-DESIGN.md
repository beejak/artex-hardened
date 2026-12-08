# System design

ARTEX is a self-hosted, LLM-driven autonomous penetration-testing platform. This
document describes the system at design depth: the runtime topology, the agent
architecture, the data model, the trust boundaries, and the operational trade-offs.

Companion documents:

- [`ARCHITECTURE.md`](ARCHITECTURE.md) — code-level package map and trust boundaries.
- [`docs/SANDBOX.md`](SANDBOX.md) — agent isolation model.
- [`docs/OPS.md`](OPS.md) — startup, configuration precedence, backup, key rotation.

---

## 1. Design goals

1. **Autonomy with brakes.** A planner decomposes a goal into intents; workers run
   real tools. Every autonomous action passes through scope gates, approval gates,
   argv rules, and budgets.
2. **Evidence over assertion.** Findings must carry the captured request/response
   that proves them, via a recording proxy and a browser extension.
3. **Reproducible supply chain.** Images are built from source with SHA-256-pinned
   third-party tooling; agent processes run unprivileged.
4. **Operational auditability.** Two linked graphs — what exists, and what was tried —
   plus an immutable approval history.

---

## 2. Runtime topology

```mermaid
flowchart TB
    subgraph host["Docker host"]
        subgraph net_default["network: default"]
            panel["artex (panel / control plane)<br/>Go binary + embedded Next.js UI<br/>:8787 UI + API, :8788 recording proxy<br/>planner + worker loops, JWT auth"]
            pg[("postgres:16<br/>:5432<br/>asset graph + exploration graph<br/>findings, secrets (AES-256-GCM)")]
        end
        subgraph net_runner["network: runner-net"]
            runner["artex-runner<br/>:8789<br/>the ONLY service that mounts /var/run/docker.sock<br/>spawns per-task sandbox containers"]
        end
        subgraph net_egress["network: egress-net (per task, disposable)"]
            worker["artex-worker<br/>unprivileged uid 10001<br/>agent Bash / HTTP tools"]
            egress["artex-egress-proxy<br/>per-task egress audit + allowlist"]
        end
        panel --> pg
        panel <-->|"ARTEX_RUNNER_TOKEN"| runner
        runner -->|"creates"| worker
        runner -->|"creates"| egress
        worker -->|"outbound via"| egress
    end

    op["Operator browser"] -->|"https://127.0.0.1:8787"| panel
    llm["LLM API<br/>Anthropic / OpenAI / Ollama"] <--> panel
    target["Target scope"] <-- egress
```

Key facts:

| Element | Port | Network(s) | Privilege |
|---|---|---|---|
| `artex` panel | 8787 (UI/API), 8788 (proxy) | `default`, `runner-net` | root in container, `no-new-privileges`; agents run as uid 10001 |
| `postgres` | 5432 (internal) | `default` | DB superuser, SCRAM auth, no host port |
| `artex-runner` | 8789 (health) | `runner-net` | **mounts `docker.sock`** — the only host-privileged service |
| `artex-worker` | — | `egress-net` | uid 10001, `nologin`, disposable per task |
| `artex-egress-proxy` | — | `egress-net` | disposable per task |

The panel holds DB credentials, LLM keys and JWT keys but **never** mounts the Docker
socket. Container orchestration is isolated in `artex-runner`, which the panel reaches
over `runner-net` with a bearer token. This is the central privilege-separation
decision: a compromised agent process cannot reach the host Docker API.

---

## 3. Agent architecture

```mermaid
flowchart LR
    subgraph roles["LLM roles (agent package)"]
        goals["goals<br/>write goals + constraints"]
        planner["planner<br/>read route, query asset graph,<br/>emit intents"]
        worker["worker<br/>claim intent, run tools,<br/>write facts + findings"]
        mainagent["mainagent<br/>target-only guard"]
        retester["retester<br/>re-verify findings"]
    end

    subgraph controls["execution controls"]
        guard["guard / intercept<br/>PreToolUse approval gate"]
        egress_gov["egress<br/>noise governor, rate/jitter"]
        sandbox["sandbox<br/>worker container lifecycle"]
    end

    planner -->|"addOneIntent"| worker
    worker --> guard --> worker
    worker --> egress_gov
    worker --> sandbox
    worker -->|"addFinding / prove_goal"| planner
```

The loop is **goal → intents → tool calls → findings**, not a single chat session.
Each intent is persisted as an exploration node, so planning itself is auditable.

---

## 4. End-to-end sequence

```mermaid
sequenceDiagram
    autonumber
    participant O as Operator
    participant P as Panel
    participant PG as Postgres
    participant W as Worker
    participant G as Guard (intercept)
    participant R as Runner
    participant E as Egress proxy
    participant T as Target

    O->>P: create task (goal + scope)
    P->>PG: write task + seed exploration graph
    P->>PG: goals/constraints (goals role)
    loop planning
        P->>PG: query asset graph
        P->>PG: addOneIntent (exploration node)
    end
    W->>P: claim intent
    W->>G: PreToolUse (command / URL / target)
    alt approved
        G-->>W: allow
    else needs human
        G-->>O: ask (sidequestion / approval queue)
        O-->>G: decision
    end
    W->>R: request sandbox (per-task worker)
    R-->>W: sandbox ready
    W->>E: outbound tool traffic (HTTP)
    E->>T: proxied request
    T-->>E: response
    E-->>W: response (captured)
    E->>PG: archive traffic snapshot
    W->>PG: write observations + findings + evidence links
    W->>P: prove_goal
    P->>PG: mark goal met / complete task
```

---

## 5. Data model — the two graphs

| Graph | Question | Lives in | Backed by |
|---|---|---|---|
| **Asset graph** | *What exists?* | `assets`, `companies`, `company_scope`, `task_scope` | recon + enrichment |
| **Exploration graph** | *What was tried?* | `explorations`, `exploration_nodes`, `activity`, `intent_*`, `coverage_*` | every intent + tool call |

Anchors (`finding_assets`) tie a finding to the assets that justify it; traffic
snapshots are archived separately and referenced from findings
(`finding_traffic`, `finding_traffic_archive`). Postgres is the single source of
truth; `db.Open` runs the idempotent `schema.sql` then numbered migrations.

---

## 6. Trust boundaries

```mermaid
flowchart TB
    subgraph untrusted["untrusted"]
        M["LLM model"]
        TO["tool output"]
        NET["target network"]
        HOST["host / docker API"]
    end
    subgraph trusted["enforced boundaries"]
        B1["untrusted-output nonce<br/>(tool output -> model)"]
        B2["argv prefix allow/deny<br/>(command -> host)"]
        B3["target gate + PinnedDialer<br/>(URL -> network)"]
        B4["AES-256-GCM + KeyDir<br/>(secrets -> disk)"]
        B5["approval audit log<br/>(decision -> history)"]
    end
    M --> B1
    TO --> B1
    NET --> B3
    HOST --> B2
    B1 --> M
    B2 --> HOST
    B3 --> NET
    B4 --> B4
    B5 --> B5
```

| Boundary | What enforces it |
|---|---|
| Tool output → model | Nonce-tagged untrusted-output markers (`ARTEX_UNTRUSTED_BOUNDARY`, on by default) |
| Command → host | Exact-prefix allow rules; wrappers/pipelines/substitutions do not inherit an allow |
| URL → network | Target gate + `PinnedDialer` + `RedirectCheck`; re-resolves DNS at dial time |
| Secrets → disk/log | AES-256-GCM, nonce per value, AAD `table.column`; JWT keys in `KeyDir()` only |
| Approval → audit | Every decision records approver, source, decision; queryable history |

The **docker.sock isolation** (panel never mounts it; only `artex-runner` does) is a
sixth, structural boundary: it prevents a compromised agent from escaping the sandbox
to the host's container runtime.

---

## 7. Deployment views

### 7.1 Build from source (default)

```mermaid
flowchart LR
    src["git clone"] --> web["web: Next.js<br/>static export"]
    src --> go["build: Go binary<br/>(embedui)"]
    src --> tools["tools: nuclei/httpx/subfinder/<br/>katana/ffuf/dalfox/sqlmap<br/>(SHA-256 verified)"]
    tools --> rt["runtime: python:3.12-slim<br/>+ bbot + playwright + chromium"]
    web --> go --> rt
    rt --> img["artex:local"]
```

### 7.2 Prebuilt (GHCR)

```bash
docker pull ghcr.io/beejak/artex-hardened:dev
docker pull ghcr.io/beejak/artex-hardened-runner:dev
docker pull ghcr.io/beejak/artex-hardened-worker:dev
docker pull ghcr.io/beejak/artex-hardened-egress-proxy:dev
```

---

## 8. Scaling & operations

- **Vertical, single-host.** The design targets one Docker host: the panel, Postgres,
  and runner are long-lived; worker + egress containers are short-lived per task.
- **The runner is the fan-out point.** It instantiates worker + egress containers on
  `egress-net` per task. Isolation depends on the runner being the only socket holder.
- **Postgres is the bottleneck.** Both graphs, findings, secrets, and the approval
  history live there. Backup = the Postgres volume + `KeyDir()`.
- **No auto-update.** This lineage has no self-update path; upgrades are deliberate
  (rebuild/pull a pinned tag and recreate containers).

See [`docs/OPS.md`](OPS.md) for backup, key rotation, and configuration precedence.
