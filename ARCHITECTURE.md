# Advent of Code Agentic — System Architecture

> **Purpose:** High-level architecture for `brotherlogic/adventofcode-agentic` — a hands-free, purely agentic system that discovers unsolved Advent of Code puzzles, dispatches them through a GitHub-driven coding loop (`seraphine-adventofcode-agentic-solve`), builds and deploys solutions into a unified Go Super Solver, validates answers against Advent of Code, and iterates automatically on failures.

---

## 1. Core Principles & Invariants

Every component in this system upholds the following invariants:

1. **Public Repo, Private AoC Assets (Copyright Compliance):** `brotherlogic/adventofcode-agentic` is a **public** repository. Full AoC puzzle prose and real puzzle inputs are **never** committed to git or posted to public GitHub issues. Issues contain only metadata (e.g., `Solve 2015 Day 1 Part 1`) and structured validation feedback.
2. **Strictly Blind Coding Agent:** The coding agent (`seraphine-adventofcode-agentic-solve`) sees **only** the puzzle specification (including sample inputs/outputs) served privately by the Controller. Real puzzle inputs are owned exclusively by the Controller and only ever passed to the deployed Super Solver at runtime.
3. **Dedicated AoC Account:** All AoC interactions run against a dedicated `brotherlogic-automation` AoC account, completely isolated from personal hand-solved progress.
4. **24-Hour Release Buffer:** The Controller never selects or fetches the current day's puzzle during December. A day is only eligible once at least **24 hours** have elapsed since its release in `America/New_York` time (`day < current_est_day` in the current December).
5. **Single Active Puzzle, Oldest-First:** At most **one** puzzle issue is actively being worked on at a time, progressing oldest-first (`2015 Day 1 Part 1 → Part 2 → Day 2 ... → present`). This prevents PR merge conflicts, respects AoC's account-wide submission cooldowns, and tests the pipeline on simpler early years first.
6. **Respectful AoC Automation:** All AoC HTTP traffic flows through a single centralized rate limiter and persistent cache in the Controller. Specs and inputs are cached permanently in `pstore`, custom `User-Agent` headers identify the project and maintainer, and AoC's dynamic submission wait timers are persisted and strictly honored across restarts.
7. **Public-Repo Defense in Depth:** All GitHub Actions CI runs strictly on GitHub-hosted `ubuntu-latest` runners (no self-hosted Actions runners attached to the public repo). Agent PRs are path-restricted to puzzle solver packages only, external users and fork PRs are ignored, and the Super Solver runs sandboxed in Kubernetes.
8. **Homelab-Native & Testable:** Runs in the existing Kubernetes/Flux homelab reusing `pstore`, `githubridge`, Prometheus, and `seraphine`, with all external dependencies (`pstore`, `githubridge`, AoC HTTP, Super Solver gRPC) hidden behind narrow Go interfaces for deterministic unit testing.

---

## 2. System Topology

```mermaid
flowchart TB
    subgraph External["External Services"]
        AOC["Advent of Code<br/>(brotherlogic-automation)"]
        GH["GitHub<br/>(brotherlogic/adventofcode-agentic)"]
        GHA["GitHub Actions<br/>(ubuntu-latest CI/CD)"]
        REG["ghcr.io<br/>(Multi-arch Images)"]
    end

    subgraph Homelab["Kubernetes Homelab"]
        FLUX["Flux CD"]
        PSTORE["pstore<br/>(KV State & Cache)"]
        GHB["githubridge<br/>(GitHub gRPC Bridge)"]
        PROM["Prometheus<br/>(Metrics & Alerts)"]

        subgraph Namespace["Namespace: adventofcode-agentic"]
            CTRL["Unified Controller<br/>(Go gRPC + Reconciler + AoC Rate Limiter)"]
            SOLVER["Go Super Solver<br/>(gRPC SolverService, NetworkPolicy-isolated)"]
        end

        subgraph SeraphineSys["Existing Seraphine Infrastructure"]
            SERA["Seraphine + Devcontainer Manager<br/>(seraphine-adventofcode-agentic-solve workflow)"]
            CLI["aocctl CLI<br/>(spec / cookie / status)"]
        end
    end

    CTRL <-->|"Throttled HTTPS<br/>(specs, inputs, stars, submit)"| AOC
    CTRL <-->|"gRPC"| PSTORE
    CTRL <-->|"gRPC (issues, labels, comments)"| GHB
    CTRL -->|"gRPC Solve(year,day,part,data)"| SOLVER
    SOLVER -->|"gRPC Register(version, capabilities)"| CTRL
    PROM -->|"Scrape /metrics"| CTRL

    GHB <-->|"GitHub API"| GH
    SERA <-->|"Watch seraphine-adventofcode-agentic-solve issues & push PRs"| GH
    SERA -->|"Run aocctl spec"| CLI
    CLI -->|"Private gRPC GetPuzzleSpec"| CTRL

    GH -->|"PR / Tag Triggers"| GHA
    GHA -->|"Automerge + Push Images"| REG
    FLUX -->|"Watch ImagePolicy & Rollout"| REG
    FLUX -->|"Deploy Updates"| SOLVER
    FLUX -->|"Deploy Updates"| CTRL
```

---

## 3. Core Components

### 3.1 Unified Controller (`controller/`)

A single long-running Go Kubernetes Deployment that consolidates the hub and finder responsibilities into one state owner. It exposes gRPC APIs, Prometheus metrics (`/metrics`), and runs an internal reconciliation loop.

**Responsibilities:**

- **Puzzle Discovery & Star Sync:**
  - Syncs earned star status from AoC's `/events` and `/{year}` calendar pages into `pstore` (heavily cached and rate-limited).
  - Automatically handles calendar differences: **25 days** for `2015–2024` and **12 days** for `2025+`.
  - Enforces Part 1 → Part 2 ordering (Part 2 cannot be fetched or worked on until Part 1 is accepted by AoC).
  - Enforces the **24-hour release buffer** (`America/New_York`) for live December puzzles.
  - **Final-Day Part 2 Auto-Claim:** Once all prior stars of a year are complete (49 stars for 2015–2024, 23 stars for 2025+), automatically claims the final-day Part 2 completion star directly on AoC without opening a GitHub issue or requiring solver code.
- **Cached Spec & Data Vault:**
  - Fetches puzzle specs (`/{year}/day/{day}`) on demand, extracts Part 1 / Part 2 article prose, caches permanently in `pstore`, and serves privately via `GetPuzzleSpec`. (Re-fetches the day's page once after Part 1 is solved to capture newly unlocked Part 2 prose.)
  - Fetches real puzzle inputs (`/{year}/day/{day}/input`) once per `(year, day)`, caches permanently in `pstore`, and **never** exposes them to the coding agent or GitHub.
- **Centralized AoC Rate Limiter & Submitter:**
  - Single choke point for all outbound AoC HTTP requests, enforcing a minimum inter-request spacing, custom `User-Agent` (`github.com/brotherlogic/adventofcode-agentic by <contact>`), and persisted submission cooldowns (`next_submit_allowed_at` in `pstore`).
  - Parses AoC submission HTML responses into typed outcomes:
    - `CORRECT` (`"That's the right answer!"`)
    - `TOO_HIGH` / `TOO_LOW` / `WRONG` (extracting any wait duration like `"You have 1m 23s left to wait"`)
    - `RATE_LIMITED` (respects returned cooldown without counting as a failed attempt)
    - `ALREADY_SOLVED` (re-syncs star state)
    - `AUTH_EXPIRED` (triggers session circuit breaker)
  - Deduplicates candidate answers against prior failed attempts stored in `pstore` so the Controller **never** submits the exact same wrong answer twice.
- **GitHub Issue & Baton-Pass Orchestration (`PostNextProblem` & Reconciler):**
  - Runs `PostNextProblem` when no active puzzle issue is open to select the oldest eligible unsolved `(year, day, part)` that is not marked `stuck`.
  - Creates a metadata-only GitHub issue (`Solve <Year> Day <Day> Part <Part>`), assigns `brotherlogic-automation`, and applies the `seraphine-adventofcode-agentic-solve` label.
  - Tracks the Super Solver's reported `build_version` and implemented `(year, day, part)` capabilities so it only invokes `Solve` once a newly merged PR has actually rolled out via Flux.
  - Owns posting structured failure diagnostics, re-applying `seraphine-adventofcode-agentic-solve` for retries, parking `stuck` issues after max attempts, and closing issues once AoC confirms the answer.
- **Session Cookie Circuit Breaker:**
  - On detecting an expired/invalid AoC session cookie (`AUTH_EXPIRED`), immediately pauses all outbound AoC HTTP calls, sets Prometheus gauge `aoc_session_valid=0`, and opens a single operational GitHub issue (`Refresh AoC session cookie`, with **no** `seraphine-*` label).
  - Accepting a fresh cookie via `SetCookie` validates it against AoC, resets the circuit breaker (`aoc_session_valid=1`), and automatically closes the operational alert issue.

**Planned gRPC Surface (`proto/aoc_agentic.proto`):**

```protobuf
service ControllerService {
  // Used by seraphine-adventofcode-agentic-solve (via aocctl) — returns puzzle prose ONLY, never real input.
  rpc GetPuzzleSpec(GetPuzzleSpecRequest) returns (GetPuzzleSpecResponse);

  // Used by Super Solver heartbeat/startup to advertise build SHA & implemented puzzles.
  rpc RegisterSolver(RegisterSolverRequest) returns (RegisterSolverResponse);

  // Admin / Operator RPCs (also exposed via aocctl CLI).
  rpc PostNextProblem(PostNextProblemRequest) returns (PostNextProblemResponse);
  rpc SetCookie(SetCookieRequest) returns (SetCookieResponse);
  rpc GetStatus(GetStatusRequest) returns (GetStatusResponse);
  rpc UnstickPuzzle(UnstickPuzzleRequest) returns (UnstickPuzzleResponse);
}

service SolverService {
  // Single string answer matches AoC's form submission directly (avoids int32/int64/zero ambiguity).
  rpc Solve(SolveRequest) returns (SolveResponse);
  rpc GetCapabilities(GetCapabilitiesRequest) returns (GetCapabilitiesResponse);
}
```

---

### 3.2 Go Super Solver (`solver/`)

A single long-running Go Kubernetes Deployment capable of solving any `(year, day, part)` puzzle across all AoC years.

- **Single Unified Binary & Registry:**
  - Puzzles live under `solver/puzzles/y<YYYY>/day<DD>.go` with companion sample tests in `solver/puzzles/y<YYYY>/day<DD>_test.go`.
  - Each implemented part registers itself in a central puzzle registry (`Register(year, day, part, solveFn)`), allowing `GetCapabilities` and startup heartbeats to report the exact set of implemented `(year, day, part)` keys alongside the embedded `build_version` (git commit SHA / semver tag injected via `-ldflags`).
- **Clean Answer Contract:**
  - `Solve(year, day, part, data)` returns `(answer string, duration_ms int64, build_version string)` or a typed gRPC error (`Unimplemented`, `InvalidArgument`, `DeadlineExceeded`, `Internal`).
  - Returning a `string` directly matches AoC's `answer=<string>` submission parameter and cleanly supports integers, large 64-bit/arbitrary-precision numbers, `0`, and string/OCR answers without type-field ambiguity.
- **Runtime Sandboxing:**
  - Runs as non-root with a read-only root filesystem, bounded CPU/memory requests & limits, and per-RPC solve timeouts enforced by both Controller and Solver contexts (e.g., default 60s–120s).
  - Protected by a Kubernetes `NetworkPolicy` permitting **only** ingress gRPC from the Controller pod and outbound registration to the Controller (all internet and lateral cluster egress denied).

---

### 3.3 Seraphine Coding Agent (`seraphine-adventofcode-agentic-solve`)

Reuses the existing `seraphine` + `devcontainer-manager` infrastructure by adding a dedicated `seraphine-adventofcode-agentic-solve` workflow tailored to AoC puzzle solving.

- **Trigger & Scope:**
  - Triggered when an issue in `brotherlogic/adventofcode-agentic` is assigned to `brotherlogic-automation`, authored by the trusted owner/Controller account, and labeled `seraphine-adventofcode-agentic-solve`.
  - Runs inside a homelab devcontainer with private network access to the Controller's internal gRPC endpoint.
- **Solving Protocol:**
  1. Reads the GitHub issue title and full comment history (including any prior attempt diagnostics, observed `TOO_HIGH`/`TOO_LOW` bounds, or timeout errors).
  2. Runs `aocctl spec --year <Y> --day <D> --part <P>` to fetch the cached puzzle specification from the Controller (**strictly blind** to real puzzle input).
  3. Extracts all sample inputs and expected outputs from the puzzle specification.
  4. Follows strict TDD: writes unit tests in `solver/puzzles/y<YYYY>/day<DD>_test.go` (Red), implements a clean general-purpose Go solution in `solver/puzzles/y<YYYY>/day<DD>.go` (Green), and verifies `go test ./...` passes locally.
  5. Edits **only** files under `solver/puzzles/...` (enforced by CI guardrails).
  6. Creates a branch and opens a PR with **`Refs #<ISSUE_NUMBER>`** (explicitly **not** `Closes #<ISSUE_NUMBER>` so the issue stays open for live AoC verification).
  7. Monitors GitHub-hosted CI checks in-session, fixing any lint/test/build failures until CI is green and hands-free automerge merges the PR to `main`.
  8. **Final Step (Seraphine Termination Rule):** Removes the `seraphine-adventofcode-agentic-solve` label from the issue and terminates immediately, handing control back to the Controller.

#### Devcontainer APT Resilience

The devcontainer image (`.devcontainer/Dockerfile`) bakes in `.devcontainer/apt-retry.sh` as `/usr/local/bin/apt-get` and `/usr/local/bin/apt`, so every `apt`/`apt-get` call (including those made by devcontainer features) goes through it instead of failing the whole container build on transient Ubuntu mirror syncs.

- **Retried:** only `File has unexpected size` / `Mirror sync in progress` output, or a `404 Not Found` from `security.ubuntu.com`. All other failures fail fast with the original exit code.
- **Policy:** up to 3 retries with 5s / 15s / 45s backoff. For non-`update` commands, each retry first clears `/var/lib/apt/lists/*`, runs `dpkg --configure -a`, and runs `apt-get update`.
- **Bounded time:** worst case is 65s of backoff plus command time, per invocation.
- **`gemini-cli` removed:** the `gemini-cli` devcontainer feature is no longer installed. The `~/.gemini` mount remains because Antigravity uses it.

---

### 3.4 Operator & Agent CLI (`cmd/aocctl`)

A thin Go CLI living in this repo used by both `seraphine-adventofcode-agentic-solve` and the human operator:

- `aocctl spec --year Y --day D --part P` — Fetch cached puzzle prose from the Controller (used by `seraphine-adventofcode-agentic-solve`).
- `aocctl cookie <session>` — Update/rotate the AoC session cookie via `SetCookie`.
- `aocctl status` — Print active issue, Super Solver version, star progress, cooldown state, and stuck puzzles.
- `aocctl next` — Manually trigger `PostNextProblem`.
- `aocctl unstick --year Y --day D --part P` — Clear a puzzle's `stuck` state and re-queue it (e.g., when retrying with a stronger model later).

---

### 3.5 CI/CD & GitOps Pipeline (GitHub Actions + Flux CD)

- **GitHub Actions (`ubuntu-latest` only):**
  - **Guardrail Check (`validate-pr.yml`):** Rejects PRs from forks or untrusted authors; for automated solver PRs, verifies modified files are strictly within `solver/puzzles/...` and checks that no AoC input blobs or session tokens are committed.
  - **Test & Lint (`test.yml`):** Runs `go test -race ./...` and `go vet ./...`.
  - **Automerge (`automerge.yml`):** Automatically merges trusted PRs once all required checks pass (no manual human review gate required).
  - **Release & Image Build (`tag.yml`, `build.yml`):** Tags merges to `main`, builds multi-arch (`linux/amd64`, `linux/arm64`) Docker images embedding the git SHA/tag as `build_version`, and pushes them to `ghcr.io`.
- **Flux CD:**
  - Watches `ghcr.io` image policies for `adventofcode-agentic-controller` and `adventofcode-agentic-solver` and rolls out new versions into the `adventofcode-agentic` namespace automatically.

---

## 4. End-to-End Single-Puzzle Workflow

### 4.1 Sequence Diagram (Happy Path & Retry Loop)

```mermaid
sequenceDiagram
    autonumber
    participant CTRL as Unified Controller
    participant AOC as Advent of Code
    participant GH as GitHub Issue / PR
    participant SERA as Seraphine (seraphine-adventofcode-agentic-solve)
    participant CI as GitHub Actions + Flux
    participant SOLV as Go Super Solver

    Note over CTRL: Reconciler sees no active issue
    CTRL->>CTRL: Select oldest eligible unsolved (Y, D, P)<br/>(not stuck, >=24h past release)
    CTRL->>GH: Create issue "Solve Y Day D Part P"<br/>Assignee: brotherlogic-automation<br/>Label: seraphine-adventofcode-agentic-solve

    Note over GH,SERA: Baton -> Seraphine
    SERA->>GH: Pick up issue with label seraphine-adventofcode-agentic-solve
    SERA->>CTRL: aocctl spec (GetPuzzleSpec Y, D, P)
    CTRL->>AOC: GET /{Y}/day/{D} (if not cached in pstore)
    AOC-->>CTRL: Puzzle HTML (cached in pstore)
    CTRL-->>SERA: Puzzle prose & samples (NO real input)

    SERA->>SERA: TDD: write solver/puzzles/yY/dayD.go + _test.go<br/>run go test ./...
    SERA->>GH: Push branch & open PR ("Refs #N")
    GH->>CI: Run guardrails (path/author/fork) + go test
    CI-->>GH: Checks pass -> Automerge PR to main
    SERA->>GH: Remove label seraphine-adventofcode-agentic-solve (final step)

    Note over CI,SOLV: Build & Rollout
    CI->>SOLV: Tag -> Multi-arch image -> Flux deploys new version (v2)
    SOLV->>CTRL: RegisterSolver(version=v2, capabilities=[...(Y,D,P)])

    Note over CTRL,SOLV: Baton -> Controller (v2 > last_tested_version)
    CTRL->>AOC: GET /{Y}/day/{D}/input (if not cached in pstore)
    AOC-->>CTRL: Real puzzle input (cached permanently in pstore)
    CTRL->>SOLV: Solve(Y, D, P, real_data)
    SOLV-->>CTRL: SolveResponse(answer, duration_ms, version=v2)

    alt Solver Error or Timeout (no AoC submission burned)
        CTRL->>GH: Comment structured runtime/timeout diagnostic
        CTRL->>GH: Re-add label seraphine-adventofcode-agentic-solve (if retries left)
    else Candidate Answer Produced
        CTRL->>CTRL: Check answer not already attempted & cooldown elapsed
        CTRL->>AOC: POST /{Y}/day/{D}/answer (level=P, answer=ans)
        AOC-->>CTRL: HTML response

        alt CORRECT
            CTRL->>CTRL: Persist verified solution & star in pstore
            CTRL->>GH: Comment "Verified on AoC!" + runtime stats
            CTRL->>GH: Close issue #N
            Note over CTRL: Next tick runs PostNextProblem (e.g. Part 2)
        else WRONG (TOO_HIGH / TOO_LOW / WRONG)
            CTRL->>CTRL: Record failed answer + AoC wait timer in pstore
            alt Retries Remaining
                CTRL->>GH: Comment structured attempt feedback & bounds
                CTRL->>GH: Re-add label seraphine-adventofcode-agentic-solve
            else Max Retries Reached
                CTRL->>GH: Comment full diagnostic summary
                CTRL->>GH: Add label "stuck" + failure-class label
                CTRL->>CTRL: Mark (Y, D, P) parked in pstore
                Note over CTRL: Next tick advances PostNextProblem
            end
        end
    end
```

### 4.2 Issue State Machine (Label Baton Pass)

```mermaid
stateDiagram-v2
    [*] --> Coding: Controller opens issue\n(+seraphine-adventofcode-agentic-solve)

    Coding --> WaitingForDeploy: Agent merges PR (Refs #N)\n& removes seraphine-adventofcode-agentic-solve

    WaitingForDeploy --> Validating: Super Solver registers\nnew build_version with (Y,D,P)

    Validating --> Solved: AoC accepts answer\n(Controller closes issue)

    Validating --> Coding: Wrong answer / error / timeout\n& retries remaining\n(Controller comments & +seraphine-adventofcode-agentic-solve)

    Validating --> Parked: Max retries exhausted\n(Controller comments summary\n& adds label stuck)

    Parked --> Coding: Future human or stronger-model\nremoves stuck & adds seraphine-adventofcode-agentic-solve

    Solved --> [*]
```

---

## 5. Failure Diagnostics & Stuck-Puzzle Policy

Because `seraphine-adventofcode-agentic-solve` operates strictly blind to real puzzle input, some puzzles (e.g., input-structure-dependent Part 2s, performance scale traps, or visual ASCII-art OCR outputs) may not succeed within the automated retry budget.

- **Retry Budget (configurable defaults):**
  - Separate counters for **AoC wrong-answer submissions** (e.g., max `5`) and **build/runtime/timeout failures** (e.g., max `3`) so transient bugs don't silently exhaust answer attempts, while preventing infinite loops.
  - **Duplicate Answer Guard:** If a new Super Solver version produces the exact same answer as a previous failed attempt, the Controller skips submitting to AoC, increments the attempt counter, and tells the agent its new code produced the identical already-rejected value.
- **Structured Diagnostic Comments:**
  - Every failure comment (and the final `stuck` summary) includes:
    - Failure class: `timeout`, `runtime_error`, `duplicate_answer`, `wrong_answer_too_high`, `wrong_answer_too_low`, `wrong_answer`.
    - Solver `build_version`, execution duration, and error message / stack trace (sanitized of real input data).
    - Cumulative attempt table (attempt #, build SHA, submitted answer, AoC hint, established lower/upper numeric bounds if applicable).
- **Park & Skip (with Future Model-Escalation Hooks):**
  - When a puzzle hits its retry limit, the Controller applies `stuck` plus a failure-category label (e.g., `failure:timeout`, `failure:wrong-answer`), leaves the issue open with the full diagnostic summary, records it as parked in `pstore`, and immediately advances `PostNextProblem` to the next eligible unsolved puzzle.
  - Because `stuck` issues preserve the complete structured history and labels, a future workflow can easily re-queue `stuck` issues to a stronger reasoning model without redesigning the Controller or Super Solver.

---

## 6. Persistent State (`pstore` Schema)

All persistent state is owned exclusively by the Unified Controller and stored in `pstore` under a dedicated key prefix (`adventofcode-agentic/`):

| Key Pattern | Contents | Mutability |
| :--- | :--- | :--- |
| `adventofcode-agentic/auth/cookie` | AoC `session` cookie + validity status (`valid` / `expired`) + alert issue ID | Updated via `SetCookie` / circuit breaker |
| `adventofcode-agentic/aoc/throttle` | Persisted `last_request_at` and `next_submit_allowed_at` timestamps | Updated on every AoC HTTP call |
| `adventofcode-agentic/aoc/calendar/{year}` | Cached star map per day (`0`, `1`, `2` stars) + `last_synced_at` | Synced lazily & updated on solve |
| `adventofcode-agentic/aoc/spec/{year}-{day}-{part}` | Cached extracted puzzle prose (Part 1 or Part 2) | Write-once immutable cache |
| `adventofcode-agentic/aoc/input/{year}-{day}` | Cached real puzzle input | Write-once immutable cache |
| `adventofcode-agentic/state/active_issue` | Current active issue proto: `issue_id`, `(year, day, part)`, `last_tested_version`, attempt history, bounds, status | Updated across puzzle lifecycle |
| `adventofcode-agentic/state/solutions` | Verified solutions map `(year, day, part) -> {answer, solved_at, build_version, duration_ms}` | Append-only on verification |
| `adventofcode-agentic/state/stuck` | Map of parked `(year, day, part) -> {issue_id, reason, parked_at}` | Updated on park / `UnstickPuzzle` |

---

## 7. Security & Guardrail Model

Given that `adventofcode-agentic` is a **public** repository deploying hands-free into a private homelab cluster:

1. **No Self-Hosted GitHub Actions Runners:** All `.github/workflows/` jobs execute exclusively on GitHub-hosted `ubuntu-latest` runners.
2. **Trusted Identity Filtering:**
   - Seraphine and the Controller ignore all issues, comments, and labels not created by the trusted owner / `brotherlogic-automation` identity.
   - CI rejects pull requests originating from repository forks.
3. **Path-Scoped Agent PRs:**
   - Automated solver PRs may **only** create or modify files under `solver/puzzles/...`. Changes to `controller/`, `deployment/`, `.github/`, `proto/`, or `go.mod` cannot be automerged by the agent loop and require manual human review.
4. **Input & Secret Isolation:**
   - The Controller's `GetPuzzleSpec` RPC returns only stripped puzzle article text; real puzzle inputs have no external read RPC and are passed strictly from Controller → Super Solver via `SolveRequest.data`.
   - CI runs a leak check to verify no large raw input fixtures or AoC session cookies are committed.
5. **Super Solver Pod Isolation:**
   - Kubernetes `NetworkPolicy` restricts Super Solver traffic strictly to gRPC communication with the Controller pod.
   - Strict CPU/memory limits, read-only root filesystem, non-root execution, and enforced solve timeouts contain runaway loops or memory bombs from blind algorithms.

---

## 8. Observability & Alerting (Prometheus)

The Controller exports metrics on `/metrics` scraped by the homelab Prometheus stack:

- `aoc_agentic_stars_total{year}` — Gauge of verified stars per year.
- `aoc_agentic_puzzles_stuck_total{reason}` — Gauge of currently parked puzzles by failure category.
- `aoc_agentic_session_valid` — Gauge (`1` = valid, `0` = circuit-broken/expired; triggers immediate alert).
- `aoc_agentic_solve_duration_ms{year,day,part,result}` — Histogram of Super Solver runtimes.
- `aoc_agentic_submissions_total{outcome}` — Counter of AoC submissions (`correct`, `too_high`, `too_low`, `wrong`, `rate_limited`).
- `aoc_agentic_active_issue_age_seconds` — Gauge tracking how long the current active issue has been open (detects stalled Seraphine or Flux rollouts).

---

## 9. Planned Repository Layout

```text
adventofcode-agentic/
├── ARCHITECTURE.md            # This document
├── proto/                     # Protobuf definitions & generated Go gRPC stubs
│   └── aoc_agentic.proto
├── controller/                # Unified Controller service (gRPC, reconciler, AoC client, pstore/githubridge adapters)
│   ├── aoc/                   # Throttled AoC HTTP client, HTML parser, calendar & submitter
│   ├── reconciler/            # PostNextProblem, issue state machine, baton pass logic
│   ├── server/                # gRPC server (GetPuzzleSpec, RegisterSolver, SetCookie, ...)
│   ├── store/                 # Storage interface + pstore implementation
│   ├── github/                # GitHub interface + githubridge implementation
│   └── Dockerfile
├── solver/                    # Go Super Solver service
│   ├── registry/              # Puzzle registry & capability reporting
│   ├── puzzles/               # Agent-editable zone ONLY (y2015/day01.go, day01_test.go, ...)
│   ├── main.go                # gRPC SolverService + build_version heartbeat
│   └── Dockerfile
├── cmd/
│   └── aocctl/                # CLI for seraphine-adventofcode-agentic-solve (spec) and operator (cookie, status, next, unstick)
├── deployment/                # Kubernetes manifests, NetworkPolicy, ServiceMonitor, Flux annotations
└── .github/
    └── workflows/             # ubuntu-latest CI: PR path/author guardrails, go test, automerge, tag, Docker build
```

*(The `seraphine-adventofcode-agentic-solve` workflow itself will be added to the existing `brotherlogic/seraphine` repository following its `.agent/workflows/seraphine-*.md` convention.)*

---

## 10. Suggested Build-Out Sequence (Outside This Conversation)

1. **Proto & Interfaces:** Define `proto/aoc_agentic.proto` and core Go interfaces (`Store`, `GitHubClient`, `AoCClient`, `SolverClient`).
2. **AoC Client & Rate Limiter:** Build and unit-test HTML parsing (calendar stars, spec extraction, submission outcome + cooldown parsing), 24-hour buffer logic, caching, and session circuit breaker against recorded HTML fixtures.
3. **Go Super Solver Skeleton:** Implement `SolverService`, puzzle registry, `build_version` embedding, Day 0 smoke test, K8s manifests + `NetworkPolicy`.
4. **Unified Controller & `aocctl`:** Implement gRPC endpoints (`GetPuzzleSpec`, `RegisterSolver`, `SetCookie`, `PostNextProblem`) and the issue reconciliation state machine.
5. **CI/CD Guardrails & Flux Deployment:** Set up `ubuntu-latest` PR path/fork guardrails, `go test`, automerge, multi-arch image builds, and Flux rollout in the `adventofcode-agentic` namespace.
6. **`seraphine-adventofcode-agentic-solve` Workflow:** Add the `seraphine-adventofcode-agentic-solve` workflow to `brotherlogic/seraphine` (calling `aocctl spec`, TDD under `solver/puzzles/...`, PR with `Refs #N`, waiting for CI/automerge, removing label last) and run an end-to-end validation on 2015 Day 1!
