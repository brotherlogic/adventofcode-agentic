# adventofcode-agentic

A hands-free, agentic system for discovering, solving, building, deploying, and validating [Advent of Code](https://adventofcode.com/) puzzles using Kubernetes, Flux CD, Go, and GitHub-driven automation (`seraphine-adventofcode-agentic-solve`).

## Documentation

- [ARCHITECTURE.md](./ARCHITECTURE.md) — System design, public-repo security invariants, and component topology.
- [MILESTONES.md](./MILESTONES.md) — Incremental delivery roadmap (M0–M6).

## Status

- **M0 (Prerequisites & Environment Setup):** Baseline GitHub Actions workflows (`create-pr.yml`, `test.yml`, `automerge.yml`) running strictly on `ubuntu-latest`, repository auto-merge ruleset, and cross-repo homelab provisioning requests are in place.
