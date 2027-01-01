# CLAUDE.md

## This repository

This is `Aqru/gcsim`, a modified version of `genshinsim/gcsim`. Where the sections below say otherwise, this section wins.

- Branch from `lab` and open pull requests here, with base `lab`. Open nothing in `genshinsim/gcsim`: no issues, no pull requests, no comments.
- `main` mirrors the original, do not commit to it. Never rewrite the history of `lab`.
- Every pull request adds its own line to "What this version adds" in `README.md`, with a link to itself: what was wrong and what it is now.
  A pull request with nothing to tell a user puts its number into the comment at the end of that section. `internal/tests/changes` fails when a merged one is missing.

## Skills

Project skills live in `.claude/skills/` and work without any external plugin installed:

- **`gcsim-implement`** (`/gcsim-implement`): implement a ticket on its own branch and open a PR against `upstream`.
- **`gcsim-tdd`** (`/gcsim-tdd`): red → green test-first loop.
- **`gcsim-review-changes`** (`/gcsim-review-changes`): two-axis (Standards + Spec) review of a diff. Named to avoid colliding with the built-in `/code-review`.
- **`gcsim-triage`** (`/gcsim-triage`): move upstream issues and external PRs through the triage state machine.
- **`gcsim-grilling`** (`/gcsim-grilling`): stress-test a plan or decision with rounds of questions until shared understanding.
- **`gcsim-domain-modeling`** (`/gcsim-domain-modeling`): build and sharpen the glossary and ADRs (`CONTEXT.md`, `docs/adr/`).

These skills are vendored copies of the `mattpocock-skills` plugin. `gcsim-tdd`, `gcsim-review-changes` and `gcsim-triage` are adapted for this repo's fork workflow and the `docs/agents/` config below; `gcsim-grilling` and `gcsim-domain-modeling` are verbatim.

## Agent skills

### Issue tracker

Issues are tracked as GitHub issues on the **upstream** repo `genshinsim/gcsim` (not the `origin` fork); all `gh` commands must pass `--repo genshinsim/gcsim`. See `docs/agents/issue-tracker.md`.

### Triage labels

The five canonical triage labels (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`), created and applied on upstream `genshinsim/gcsim`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `CONTEXT.md` + `docs/adr/` at the repo root. See `docs/agents/domain.md`.
