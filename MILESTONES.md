# Advent of Code Agentic — Milestone Roadmap

> **Reference Architecture:** [ARCHITECTURE.md](./ARCHITECTURE.md)  
> **Strategy:** Vertical-slice ("walking skeleton") delivery — deploy a live Controller ↔ Super Solver ↔ Flux loop early, then layer in AoC read/cache, live submissions (`--dry-run-submit` → live), failure/security guardrails, hands-free `seraphine-adventofcode-agentic-solve`, and v1 acceptance drills.  
> **Execution Format:** Each milestone is sized for 1–2 focused interactive sessions and structured with clear scope, deliverables, and objective exit criteria so any milestone can optionally be filed directly into `seraphine` as a parent tracking issue.

---

## Roadmap Overview

```mermaid
flowchart LR
    M0["M0: Homelab & Account<br/>Prerequisites"]
    M1["M1: Walking Skeleton<br/>(Proto + Day 0 + Flux)"]
    M2["M2: AoC Read, Cache,<br/>Stars & Cookie Breaker"]
    M3["M3: Issue Loop & Live<br/>Submission (Dry-Run -> Live)"]
    M4["M4: Retry/Stuck Loop &<br/>Public-Repo Guardrails"]
    M5["M5: seraphine-adventofcode-agentic-solve<br/>(brotherlogic/seraphine)"]
    M6["M6: v1 Acceptance<br/>(Days 1-3 Soak + Fault Drills)"]

    M0 --> M1
    M1 --> M2
    M2 --> M3
    M3 --> M4
    M4 --> M5
    M5 --> M6
```

| Milestone | Focus | Primary Deliverable |
| :--- | :--- | :--- |
| **M0** | Prerequisites (Manual Ops) | `brotherlogic-automation` AoC account, K8s namespace, Flux policies for `ghcr.io` |
| **M1** | Walking Skeleton | Live Controller + Day 0 Go Super Solver in K8s via Flux, `aocctl status`, Prometheus `/metrics` |
| **M2** | AoC Read & Vault | Cached spec/input vault, star discovery, 24h buffer, `aocctl spec`, expired-cookie circuit breaker |
| **M3** | Issue Loop & Submission | `PostNextProblem`, `--dry-run-submit` → live AoC submission earning 2015 Day 1 Part 1 (manual PR) |
| **M4** | Retries & Guardrails | Full retry/`stuck` state machine, `ubuntu-latest` PR path/fork guardrails + automerge, K8s `NetworkPolicy` |
| **M5** | `seraphine-adventofcode-agentic-solve` | Seraphine-hosted workflow, Controller `--solver-label`, and `postCreate.sh` `aocctl` install solving 2015 Day 1 Part 2 hands-free |
| **M6** | v1 Acceptance & Drills | Hands-free 2015 Days 1–3 (6 stars) + retry, `stuck`, and cookie-expiry fault drills |

---

## Milestone 0: Prerequisites & Environment Setup *(Manual Ops)*

**Goal:** Prepare external accounts and cluster plumbing needed before deploying live pods. *(Can be done alongside local development in M1.)*

### Scope
- [x] Create dedicated `brotherlogic-automation` Advent of Code account and capture an initial `session` cookie.
- [x] Provision the `adventofcode-agentic` Kubernetes namespace in the homelab cluster *(requested in `brotherlogic/prod#1041`)*.
- [x] Configure Flux CD `ImageRepository` / `ImagePolicy` / `Kustomization` watching `ghcr.io/brotherlogic/adventofcode-agentic-controller` and `ghcr.io/brotherlogic/adventofcode-agentic-solver` *(requested in `brotherlogic/prod#1041`)*.
- [x] Verify `brotherlogic-automation` collaborator permissions on `brotherlogic/adventofcode-agentic` (issue assignment, labels, PR creation, automerge token) and confirm `githubridge` can access the repo.

### Deliverable
Cluster namespace, Flux image automation targeting `ghcr.io`, and dedicated AoC account ready to receive deployments.

---

## Milestone 1: Walking Skeleton — Proto, Controller Shell, Day 0 Super Solver & Flux

**Goal:** Stand up the full code → CI (`ubuntu-latest`) → `ghcr.io` → Flux → K8s gRPC → Prometheus pipeline with a minimal Day 0 smoke puzzle before adding any AoC HTTP complexity.

**Depends on:** M0 (for final live cluster verification)

### Scope
- [x] Initialize Go module (`go.mod`) and repository layout (`proto/`, `controller/`, `solver/`, `cmd/aocctl/`, `deployment/`, `.github/workflows/`).
- [x] Define `proto/aoc_agentic.proto` (`ControllerService` + `SolverService` with string-based `SolveResponse`, `build_version`, and capabilities) and generate Go gRPC stubs.
- [x] Define narrow Go interfaces in `controller/` (`Store`, `GitHubClient`, `AoCClient`, `SolverClient`) with real `pstore`/`githubridge` adapters and in-memory test fakes.
- [x] Build the Go Super Solver (`solver/`):
  - Puzzle registry (`Register(year, day, part, solveFn)`) + `GetCapabilities` RPC.
  - Build-time `build_version` injection via `-ldflags`.
  - Startup and periodic `RegisterSolver` heartbeat to the Controller.
  - `solver/puzzles/y0000/day00.go` + `day00_test.go` smoke puzzle returning `"123"`.
- [x] Build the Unified Controller shell (`controller/`):
  - gRPC server handling `RegisterSolver` and `GetStatus`.
  - Prometheus `/metrics` endpoint + initial solver health/version gauges.
  - Smoke RPC/method invoking `SolverService.Solve` for Day 0.
- [x] Build `cmd/aocctl` with `status` subcommand (prints live solver `build_version` and registered capabilities).
- [x] Add multi-arch Dockerfiles (`controller/Dockerfile`, `solver/Dockerfile`), K8s `Deployment`/`Service`/`ServiceMonitor` manifests under `deployment/`, and `ubuntu-latest` GitHub Actions workflows (`test.yml`, `tag.yml`, multi-arch `ghcr.io` push).

### Deliverable
Controller and Go Super Solver running live in the `adventofcode-agentic` namespace via Flux, registering over gRPC with versioned capabilities and exporting Prometheus metrics.

### Exit Criteria
- `go test -race ./...` and `go vet ./...` pass locally and in GitHub Actions.
- Merging to `main` tags a release, builds `linux/amd64` + `linux/arm64` images to `ghcr.io`, and Flux rolls out both deployments cleanly.
- `aocctl status` reports the live Super Solver `build_version` (git SHA/tag) and capability `(0, 0, 1)`.
- Controller successfully invokes Day 0 Part 1 on the live Super Solver and receives `"123"`.
- Prometheus successfully scrapes the Controller `/metrics` endpoint.

---

## Milestone 2: AoC Client, Spec/Input Vault, Star Discovery & Cookie Circuit Breaker

**Goal:** Implement all **read-only** Advent of Code capabilities with strict centralized throttling, permanent `pstore` caching, the 24-hour release buffer, and automatic session-expiry protection.

**Depends on:** M1

### Scope
- [x] Implement `controller/aoc` HTTP client:
  - Custom `User-Agent` identifying `github.com/brotherlogic/adventofcode-agentic` and maintainer contact.
  - Centralized rate limiter enforcing minimum spacing between all outbound AoC HTTP requests, persisted in `pstore` (`adventofcode-agentic/aoc/throttle`).
  - HTML parsers unit-tested against recorded AoC HTML fixtures:
    - `/events` and `/{year}` star discovery (handling 25 days for `2015–2024` and 12 days for `2025+`).
    - `/{year}/day/{day}` puzzle prose extraction (separating Part 1 and Part 2 article text cleanly).
    - `/{year}/day/{day}/input` raw input retrieval.
    - Auth-expiry detection (`AUTH_EXPIRED` on login redirect / unauthenticated pages).
- [x] Implement write-once `pstore` caching for puzzle specs (`spec/{Y}-{D}-{P}`) and real puzzle inputs (`input/{Y}-{D}`), plus lazily synced calendar cache (`calendar/{Y}`).
- [x] Implement eligible next-puzzle selector:
  - Oldest-first (`2015 Day 1 Part 1 → present`), strictly Part 1 before Part 2, skipping parked `stuck` puzzles.
  - Hard **24-hour release buffer** in `America/New_York` time (never selects current day in December).
- [x] Implement `GetPuzzleSpec` RPC + `aocctl spec --year Y --day D --part P` (strictly serving puzzle prose ONLY — zero external RPC for real puzzle inputs).
- [x] Implement `SetCookie` RPC + `aocctl cookie <session>` + expired-cookie circuit breaker:
  - On `AUTH_EXPIRED`, immediately halt outbound AoC HTTP calls, set `aoc_session_valid=0`, and open a single operational GitHub issue (`Refresh AoC session cookie`, with **no** `seraphine-*` label).
  - On valid `SetCookie`, validate session, restore `aoc_session_valid=1`, resume AoC calls, and auto-close the alert issue.

### Deliverable
Controller securely caches AoC specs, inputs, and star calendars in `pstore`; `aocctl spec` serves clean puzzle text privately; expired cookies cleanly pause automation and alert via Prometheus + GitHub.

### Exit Criteria
- Unit tests against recorded HTML fixtures pass for calendar parsing (25-day & 12-day), Part 1/Part 2 spec extraction, 24-hour EST boundary conditions, cache-hit zero-HTTP guarantees, and circuit-breaker transitions.
- Pushing the `brotherlogic-automation` cookie via `aocctl cookie` sets `aoc_session_valid=1`.
- Running `aocctl spec --year 2015 --day 1 --part 1` returns clean 2015 Day 1 Part 1 prose; running it a second time serves from `pstore` with zero outbound AoC requests.
- `aocctl status` displays the synced star summary and identifies `2015 Day 1 Part 1` as the next eligible puzzle.
- Setting an invalid cookie trips the circuit breaker (`aoc_session_valid=0`, alert issue opened); restoring the valid cookie auto-closes the alert issue and resumes cleanly.

---

## Milestone 3: GitHub Issue Loop (`PostNextProblem`) & Live AoC Submission

**Goal:** Complete the Controller's end-to-end happy-path loop — opening metadata-only puzzle issues, waiting for a newly rolled-out Super Solver version, solving on real input, submitting to AoC (ramped via `--dry-run-submit`), and advancing to Part 2.

**Depends on:** M2

### Scope
- [ ] Implement AoC answer submission (`POST /{year}/day/{day}/answer`) and recorded-HTML response parser:
  - Typed outcomes: `CORRECT`, `TOO_HIGH`, `TOO_LOW`, `WRONG`, `RATE_LIMITED`, `ALREADY_SOLVED`, `AUTH_EXPIRED`.
  - Dynamic cooldown parser (extracting `"You have Xm Ys left to wait"` and default cooldowns) persisted in `pstore` (`next_submit_allowed_at`).
  - Final-day Part 2 auto-claim logic (claiming the 50th star for `2015–2024` or 24th star for `2025+` once all prior stars of a year are complete; covered by unit tests).
- [ ] Add `--dry-run-submit` flag to Controller (executes full solve & throttle checks, logs candidate answer, skips live HTTP POST to AoC).
- [ ] Implement Controller reconciler loop + `PostNextProblem` RPC (`aocctl next`):
  - Enforces at most **1 active puzzle issue** at a time (`adventofcode-agentic/state/active_issue`).
  - Opens metadata-only issue `Solve <Year> Day <Day> Part <Part>` assigned to `brotherlogic-automation` with label `seraphine-adventofcode-agentic-solve` (no puzzle prose or real input in the issue body).
  - Waits while `seraphine-adventofcode-agentic-solve` label is present; once removed, waits until live Super Solver advertises a `build_version` newer than `last_tested_version` containing `(Y, D, P)`.
  - Fetches cached real puzzle input, invokes `SolverService.Solve(Y, D, P, data)`, and submits (or dry-runs) the answer.
  - On `CORRECT`: stores verified solution in `pstore`, updates star cache, posts verified comment with runtime/version stats, closes the GitHub issue, and advances to `PostNextProblem` (naturally posting Part 2 next!).
- [ ] Export Prometheus metrics: `aoc_agentic_stars_total`, `aoc_agentic_submissions_total`, `aoc_agentic_solve_duration_ms`, `aoc_agentic_active_issue_age_seconds`.

### Deliverable
A working Controller that drives `2015 Day 1 Part 1` from issue creation through a manually merged solver PR, dry-run validation, and live AoC star verification — automatically opening `Solve 2015 Day 1 Part 2` next.

### Exit Criteria
- Recorded-HTML submission, cooldown-persistence, and final-day Part 2 auto-claim unit tests pass.
- **Dry-run verification:** With `--dry-run-submit=true`, Controller opens `Solve 2015 Day 1 Part 1`; after manually merging a PR implementing `solver/puzzles/y2015/day01.go` (Part 1) and removing `seraphine-adventofcode-agentic-solve`, Flux deploys the new version and Controller logs the computed candidate answer without posting to AoC.
- **Live verification:** With `--dry-run-submit=false`, Controller submits the answer live to `brotherlogic-automation`, earns **Star #1 (2015 Day 1 Part 1)** on AoC, persists the solution, closes the issue, and automatically opens `Solve 2015 Day 1 Part 2` (with `aocctl spec --year 2015 --day 1 --part 2` returning the newly unlocked Part 2 spec).

---

## Milestone 4: Failure/Retry Loop, `stuck` Parking & Public-Repo Guardrails

**Goal:** Harden both the Controller's failure state machine and the public repository's CI/runtime security boundaries so hands-free agent PRs can safely iterate, automerge, and park unsolvable puzzles without human babysitting.

**Depends on:** M3

### Scope
- [ ] Complete Controller failure & retry state machine:
  - Separate configurable retry budgets for **AoC wrong answers** (e.g., `5`) and **runtime/timeout errors** (e.g., `3`, burning zero AoC submissions).
  - **Duplicate-answer guard:** skip AoC submission if a new build produces an answer already rejected for this puzzle; report duplicate explicitly in feedback.
  - **Structured diagnostic comments:** failure class (`timeout`, `runtime_error`, `duplicate_answer`, `wrong_answer_too_high`, `wrong_answer_too_low`, `wrong_answer`), solver `build_version`, duration, cumulative attempt table, and inferred lower/upper bounds (sanitized of real input).
  - Re-apply `seraphine-adventofcode-agentic-solve` label automatically while retries remain.
  - **Park & skip on max retries:** post comprehensive diagnostic summary, apply labels `stuck` + `failure:<class>` (no `seraphine-adventofcode-agentic-solve`), record parked puzzle in `pstore`, increment `aoc_agentic_puzzles_stuck_total`, and immediately advance `PostNextProblem`.
  - Implement `UnstickPuzzle` RPC + `aocctl unstick --year Y --day D --part P`.
- [ ] Implement public-repo CI guardrails (strictly `ubuntu-latest` GitHub-hosted runners):
  - `validate-pr.yml`: reject fork PRs and untrusted authors; enforce strict path restriction so automated solver PRs may **only** touch `solver/puzzles/...`; run leak check blocking raw input fixtures or AoC session cookies.
  - `automerge.yml`: hands-free automerge once `validate-pr` and `test` checks are green (no human approval required for valid solver PRs).
- [ ] Harden Super Solver Kubernetes runtime:
  - K8s `NetworkPolicy` allowing **only** gRPC traffic with the Controller pod (deny all internet and lateral egress).
  - Non-root security context, read-only root filesystem, CPU/memory limits, and strict per-solve context timeout.

### Deliverable
Hardened public-repo automerge guardrails, network-isolated Super Solver, and complete retry/`stuck` recovery loop deployed in the cluster.

### Exit Criteria
- Unit tests cover every failure transition: timeout, runtime panic/error, duplicate answer, `TOO_HIGH`/`TOO_LOW` bound tracking, max-retry park & advance, and `UnstickPuzzle`.
- Opening a test solver PR that modifies a file outside `solver/puzzles/...` (e.g., `controller/` or `.github/`) is blocked by `validate-pr.yml` and does not automerge.
- Opening a valid PR strictly inside `solver/puzzles/...` passes all checks and automerges hands-free.
- Verification from inside the Super Solver pod confirms outbound internet/cluster egress is blocked by `NetworkPolicy`.

---

## Milestone 5: `seraphine-adventofcode-agentic-solve` Workflow Integration *(Cross-Repo: `brotherlogic/seraphine`)*

**Goal:** Connect the existing `seraphine` + `devcontainer-manager` infrastructure to the Controller's GitHub loop via the dedicated Seraphine-hosted `seraphine-adventofcode-agentic-solve` workflow so puzzles are solved, tested, merged, deployed, and verified with zero human intervention.

**Depends on:** M4

### Scope
- [ ] Controller & Repo alignment (`brotherlogic/adventofcode-agentic`):
  - Update `reconciler.DefaultSolverLabel` to `seraphine-adventofcode-agentic-solve`, parameterize issue body templates, expose the Controller `--solver-label` CLI flag, and create the `seraphine-adventofcode-agentic-solve` GitHub label.
  - Install `aocctl` onto `$PATH` in `postCreate.sh` (`go install ./cmd/aocctl`, alongside `AOCCTL_ADDR` in `.devcontainer/devcontainer.json`) so devcontainer workflow sessions can invoke `aocctl spec` directly.
- [ ] Cross-repo `brotherlogic/seraphine` integration (tracked in [brotherlogic/seraphine#271](https://github.com/brotherlogic/seraphine/issues/271) and [brotherlogic/seraphine#272](https://github.com/brotherlogic/seraphine/issues/272)):
  - Add `.agent/workflows/seraphine-adventofcode-agentic-solve.md` (with symlink `.agent/workflows/seraphine-adventofcode-agentic-solve`), register it in `ISSUES.md`, and add workflow test coverage in `internal/workflow/workflow_test.go` ([brotherlogic/seraphine#271](https://github.com/brotherlogic/seraphine/issues/271)), codifying:
    1. Trusted-owner/Controller issue verification, eligibility checks (open, not `stuck`, valid title), and reading full issue comment history (including prior diagnostics, rejected answers, and numeric bounds).
    2. Fetching puzzle prose strictly via `aocctl spec --year <Y> --day <D> --part <P>` (with `go run ./cmd/aocctl` fallback; strictly blind to real input).
    3. Checking for existing open solver PRs to prevent duplicates, then strict TDD strictly within `solver/puzzles/y<YYYY>/day<DD>.go`, `day<DD>_test.go`, and `solver/puzzles/all.go` (`^solver/puzzles/.+\.go$`, verified with `go vet ./...` and `go test -race ./...`).
    4. Pushing a `solver/...` branch and opening a PR using **`Refs #<ISSUE_NUMBER>`** (explicitly **never** `Closes #<ISSUE_NUMBER>`).
    5. Monitoring GitHub-hosted CI (`validate-pr`, `test`, `automerge`) in-session and fixing any test/lint/guardrail failures until automerge lands on `main`.
    6. Removing the `seraphine-adventofcode-agentic-solve` label as the **very final step** and terminating immediately.
  - Add a Seraphine ruleset exemption in `brotherlogic/seraphine` (`internal/server/server.go` `runSync`) so `brotherlogic/adventofcode-agentic` retains its `required_approving_review_count: 0` ruleset and custom hands-free `ubuntu-latest` CI workflows (`validate-pr.yml`, `automerge.yml`) ([brotherlogic/seraphine#272](https://github.com/brotherlogic/seraphine/issues/272)).
- [x] Cross-repo `brotherlogic/githubridge` assignee support (tracked in [brotherlogic/githubridge#187](https://github.com/brotherlogic/githubridge/issues/187), PR #188 / `v0.2877.0`):
  - Added `CreateIssueRequest.assignees`, `AddAssignee` RPC, and assignee fields on `GetIssue`/`GetIssues` in `brotherlogic/githubridge`.
  - Bumped `github.com/brotherlogic/githubridge` to `v0.2877.0` in `go.mod` and wired `GithubridgeAdapter` + `Reconciler` to assign `brotherlogic-automation` on issue creation and whenever `seraphine-adventofcode-agentic-solve` is present or re-applied (retries, unstuck reuse, label repair, and active coding backfill).

### Deliverable
`seraphine-adventofcode-agentic-solve` running live against `brotherlogic/adventofcode-agentic` and autonomously solving the already-open `Solve 2015 Day 1 Part 2` issue (#78, once relabeled). *(Verified live on `v0.36.0`: PR #113 merged hands-free, Star #2 earned, #78 closed, and #114 auto-opened.)*

### Exit Criteria
- With zero human steps (after relabeling #78 to `seraphine-adventofcode-agentic-solve`), `seraphine` picks up `Solve 2015 Day 1 Part 2`, calls `aocctl spec`, writes TDD Go code under `solver/puzzles/y2015/` + `solver/puzzles/all.go`, opens a `solver/*` PR with `Refs #78`, monitors CI through hands-free automerge, and removes `seraphine-adventofcode-agentic-solve`.
- Flux deploys the updated Super Solver; Controller detects the new `build_version`, runs against real input, earns **Star #2 (2015 Day 1 Part 2)** on AoC, closes #78, and automatically opens `Solve 2015 Day 2 Part 1` labeled `seraphine-adventofcode-agentic-solve`.

---

## Milestone 6: v1 Acceptance — Multi-Day Hands-Free Soak & Fault Drills

**Goal:** Prove end-to-end autonomy across multiple consecutive days and verify every critical failure/recovery mode live in the cluster before letting the solver run continuously across the full AoC archive.

**Depends on:** M5

### Scope
- [ ] **Hands-Free Soak Test (2015 Days 1–3, 6 Stars):**
  - Let the pipeline run completely unattended through `2015 Day 2` (Parts 1 & 2) and `2015 Day 3` (Parts 1 & 2), verifying multi-day issue chaining, Part 1 → Part 2 spec unlocks, Flux rollouts, and zero manual intervention.
- [ ] **Fault Drill 1 — Wrong-Answer Retry Loop:**
  - Verify (via a controlled wrong attempt) that the Controller persists AoC's wait cooldown, posts structured `TOO_HIGH`/`TOO_LOW` feedback, re-applies `seraphine-adventofcode-agentic-solve`, and recovers cleanly on the subsequent PR without submitting duplicates.
- [ ] **Fault Drill 2 — `stuck` Park, Advance & `unstick`:**
  - Verify exhausting the retry budget posts the complete diagnostic summary, labels `stuck` + `failure:<class>`, skips the puzzle in `pstore`, advances `PostNextProblem` to the next puzzle, and that `aocctl unstick` cleanly re-queues it.
- [ ] **Fault Drill 3 — Cookie Expiry Circuit Breaker:**
  - Inject an invalid cookie via `aocctl cookie`, verify immediate AoC pause, `aoc_session_valid=0`, and single `"Refresh AoC session cookie"` issue; restore the valid cookie and verify automatic alert-issue closure and pipeline resumption.
- [ ] Verify Prometheus dashboards and alerts (`aoc_agentic_stars_total`, `aoc_agentic_session_valid`, `aoc_agentic_active_issue_age_seconds`, `aoc_agentic_puzzles_stuck_total`).

### Deliverable
Production-ready v1 hands-free Advent of Code agentic solver with 6 verified hands-free stars and all operational failure modes proven live.

### Exit Criteria
- `brotherlogic-automation` holds **6 stars** (2015 Days 1–3 complete) earned hands-free.
- All 3 fault drills (wrong-answer retry, `stuck` park/advance/`unstick`, cookie-expiry recovery) executed and passing live.
- Prometheus alerts verified; pipeline left running autonomously to progress through the archive.

---

## Post-v1 Backlog *(Explicitly Deferred)*

- **Stronger-Model Escalation:** Automated orchestrator that picks up `stuck` issues and re-dispatches them to a stronger reasoning model (using the structured diagnostic summaries and `failure:*` labels already recorded in M4).
- **Live Year-End Validation:** Live end-to-end observation of final-day Part 2 auto-claim (Day 25 Part 2 for 2015–2024 / Day 12 Part 2 for 2025+) once an entire year reaches 49 / 23 stars.
- **Performance & Cost Telemetry:** Tracking per-puzzle LLM token cost / attempt counts alongside Prometheus solve runtimes.
