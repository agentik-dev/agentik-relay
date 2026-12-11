---
adr: 13
title: The relay: one child, one worktree, one branch
status: proposed
area: The night
date: 2026-09-22
source: portfolio entry 21 from 2026-09-29 until 2026-10-17, moved under agentik-hq entry 4; amended 2026-10-13, the owner's word at 14:15, agentik-r1
---
# ADR 13: The relay: one child, one worktree, one branch

## Context
(2026-09-22; portfolio entry 21 from 2026-09-29 until 2026-10-17, moved under agentik-hq entry 4; amended 2026-10-13, the owner's word at 14:15, agentik-r1)

Each row gets a tree and a branch of its own so that a child's work never mixes with another's or with main, and the owner merges the result; a child that cannot push leaves every publish to the owner. Evidence: `night.Run` sets `NightOptions.Parallel` to 1 when it is under 1 and to 1 for an orchestrated run, and `agentik relay run` refuses `--parallel` above the machine's cores and, with `--orchestrate`, above 1; `BuildPlan` in `internal/night/plan.go` names each row's branch by its id, its worktree `.claude/worktrees/<id>` and its base `main` unless the row names one; `stageRefusal` and `Stage` (`internal/night/stage.go`) refuse a row whose worktree or branch exists, whose lock `takeLock` cannot take, or in whose tree `LiveClaude` finds a live claude, then call `WorktreeAdd` and `InstallPrePush`; `Queue.Validate` checks ids against `idShape`; the live view is `Open` in `internal/night/windows.go` and `RowStatus.Acts` in `internal/night/status.go`. `Builders` in `internal/night/run.go` reads the usage fields of the child's `subagents/*.jsonl` transcripts.

## Decision
- 13.1 `night.Run` MUST run at most one child at a time when `NightOptions.Parallel` is unset or under 1.
- 13.2 `agentik relay run --orchestrate` MUST refuse a `--parallel` value above 1.
- 13.3 `BuildPlan` MUST name each row's branch by the row's id and its worktree `.claude/worktrees/<id>` under the repo root.
- 13.4 `BuildPlan` MUST cut a row's branch from the row's `base` when it names one and from `main` otherwise.
- 13.5 `Stage` MUST refuse to stage a row whose worktree path or branch already exists.
- 13.6 `Stage` MUST refuse to stage a row whose worktree lock `takeLock` cannot take or in whose worktree `LiveClaude` finds a live claude.
- 13.7 `Queue.Validate` MUST report a problem for a row id that does not match `idShape`, `^[A-Za-z0-9][A-Za-z0-9._-]*$`.
- 13.8 `InstallPrePush` MUST write `PrePushHook`, a hook that refuses every push, as the `pre-push` hook of each relay worktree.
- 13.9 `Open` MUST start the tmux session `relay-<night>` whose first window watches the run's status when the tmux mode is `auto` or `required` and tmux is present.
- 13.10 `RowStatus` MUST carry the row's acts in `Acts` as their commits land.

## Consequences
A contributor keeps every row's writes inside its own worktree and branch, and a change that lets two children share a tree or lets a child push changes `Stage` or `InstallPrePush` under a new ADR.

## Coverage
- 13.1 to 13.2: The relay runs unattended, headless Claude Code sittings from a program of rows, one child at a time.
- 13.3 to 13.6: Each row runs in its own worktree on a branch named for the row, cut from main, or from an earlier row's branch when rows form a chain the owner merges in order.
- 13.7: A row id is one word.
- 13.8: The child never pushes (entry 4); the driver reads its ledger line, never its transcript.
- 13.9 to 13.10: The driver must show a live view: the rows, the acts as commits land, the live line.
- context: The Go relay of this repo, run as `agentik relay`, is the only driver.
