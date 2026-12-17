# adventofcode-agentic

A hands-free, agentic system for discovering, solving, building, deploying, and validating [Advent of Code](https://adventofcode.com/) puzzles using Kubernetes, Flux CD, Go, and GitHub-driven automation (`seraphine-adventofcode-agentic-solve`).

## Documentation

- [ARCHITECTURE.md](./ARCHITECTURE.md) — System design, public-repo security invariants, and component topology.
- [MILESTONES.md](./MILESTONES.md) — Incremental delivery roadmap (M0–M6).

## Devcontainer

The devcontainer is built from [`.devcontainer/Dockerfile`](./.devcontainer/Dockerfile) (base `mcr.microsoft.com/devcontainers/base:noble`).

- **APT retry wrapper:** [`.devcontainer/apt-retry.sh`](./.devcontainer/apt-retry.sh) is baked into the image as both `/usr/local/bin/apt-get` and `/usr/local/bin/apt`, shadowing the real binaries (`/usr/local/bin` precedes `/usr/bin` on `PATH` and on sudo's `secure_path`). It applies to **both** `apt` and `apt-get`, including invocations made by devcontainer features during the build.
  - **What it retries:** only transient Ubuntu mirror sync failures, i.e. output containing `File has unexpected size` or `Mirror sync in progress`, or a `404 Not Found` from `security.ubuntu.com`. Any other failure exits immediately with the original exit code.
  - **How:** up to 3 retries with backoff of 5s, 15s, then 45s. Before each retry of a non-`update` command it clears `/var/lib/apt/lists/*`, runs `dpkg --configure -a`, and re-runs `apt-get update`.
  - **Bounded time:** the worst case is 65s of backoff (5s + 15s + 45s) plus command time, per invocation. After the third retry the wrapper gives up and propagates the failing exit code.
- **`gemini-cli` feature removed:** the `gemini-cli` devcontainer feature is no longer installed. The `~/.gemini` bind mount is unchanged, since Antigravity uses it.

## Status

- **M0 (Prerequisites & Environment Setup):** Baseline GitHub Actions workflows (`create-pr.yml`, `test.yml`, `automerge.yml`) running strictly on `ubuntu-latest`, repository auto-merge ruleset, and cross-repo homelab provisioning requests are in place.
