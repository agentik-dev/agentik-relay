---
adr: 15
title: The gate, and what a red row does
status: proposed
area: The gate
date: 2026-09-22
source: and 2026-09-23, two entries merged 2026-09-29; portfolio entry 23 until 2026-10-17, moved under agentik-hq entry 4; amended 2026-10-11, the owner's word of 2026-10-10 21:06: a usage limit pauses the run; amended 2026-10-12 by entry 12
---
# ADR 15: The gate, and what a red row does

## Context
(2026-09-22 and 2026-09-23, two entries merged 2026-09-29; portfolio entry 23 until 2026-10-17, moved under agentik-hq entry 4; amended 2026-10-11, the owner's word of 2026-10-10 21:06: a usage limit pauses the run; amended 2026-10-12 by entry 12)

The gate decides a row by facts it gathers itself, never by the child's own word, and an unknown fact never passes; a red row's work stays for the owner, and a limit of the account pauses the run where a failure of the child would stop it. Evidence: `relay.Decide` in `internal/relay/gate.go` judges the gathered facts in order and `passes` names the pass statuses; `verifyLine` in `internal/night/plan.go` resolves `auto`; `verify` and `Verify.limit` in `internal/gate/gate.go` run the line under `verify_seconds` or `effects.Timeout` and compare it with its baseline; `relay.Step` (`internal/relay/machine.go`) and `relay.NightStep` (`internal/relay/night.go`) are the row and run state machines, with `SittingFailures` and `AccountStop` in `internal/relay/types.go`; `stageRefusal` (`internal/night/plan.go`) refuses a row whose worktree or branch exists; `pauseFor` (`internal/night/pause.go`) decides a pause; `ResumeBlock` (`internal/prompt/resume.go`) is what a continued child reads. A child whose result is an error, or that made no commit or left its tree dirty, is a failure of the child (`FailedResult`), which stops the run.

## Decision
- 15.1 `relay.Decide` MUST return `FailedResult` with `StreamError` for a gathered gate with no `Unrun` cause when the child's result was missing or its `is_error` was true.
- 15.2 `relay.Decide` MUST return `GreenResult` only when the child made a commit, its tree is clean, and the verify check's status is one that `passes` accepts.
- 15.3 `verifyLine` MUST resolve the queue's `verify: auto` to `make check` when `make -n check` exits 0 in the repo root.
- 15.4 `Verify.limit` MUST be the repo's `verify_seconds` when set and `effects.Timeout` (900 seconds) otherwise.
- 15.5 `verify` in `internal/gate/gate.go` MUST mark a verify line cut at its limit `CheckRed`, whatever the line's exit on main.
- 15.6 `verify` in `internal/gate/gate.go` MUST mark a failing verify line `CheckSameAsMain` when its exit and last line equal its baseline's on main.
- 15.7 `passes` MUST accept `CheckSameAsMain` as a pass.
- 15.8 `relay.Decide` MUST return `Unrun`, never `GreenResult`, when the gate did not gather its facts.
- 15.9 `relay.Step` MUST move a row from `Exited` to `Red` on `GateUnrun`.
- 15.10 `stageRefusal` MUST refuse to start a row whose worktree or branch already exists.
- 15.11 `relay.NightStep` MUST keep a `NightRunning` run running on `OnSittingRed`.
- 15.12 `relay.NightStep` MUST stop a running run with the reason on `OnSittingFailed` when the reason is in `SittingFailures`.
- 15.13 `night.Run` MUST kill every running row with `Auth` when one row fails with `Auth`.
- 15.14 `OSGit.WorktreeRemove` MUST NOT force a worktree's removal, so a child's uncommitted files stay in its tree.
- 15.15 `pauseFor` MUST return a pause, not a stop, for a `stream.KindWindow` limit that names a reset later than any reset the run last woke from, while the run is not draining, has taken fewer than `MaxPauses` (12) pauses, and the wake lies before `--until` or, with no `--until`, within `PauseReach` (6 hours).
- 15.16 `pauseFor` MUST set the wake of a limit that names no reset to the hit plus `FallbackWait` (30 minutes).
- 15.17 `relay.NightStep` MUST move a `NightPaused` run to `NightRunning` on `OnWake`.
- 15.18 `ResumeBlock` MUST list the commits since the cut and the uncommitted paths and end with `resumeSentence`, which tells the child to continue from the first act its commits do not cover.

## Consequences
A contributor who adds a gate fact adds it to `relay.Decide` in its place in the order, with an unknown value read as `Unrun`; a new stop reason joins `SittingFailures` only when it is the child's failure, never a red of the packet.

## Coverage
- 15.1: A child whose result is an error is red.
- 15.2: Otherwise the row is green only when three checks hold: the child made a commit, its tree is clean, and the verify line is green or exits as its baseline on main did.
- 15.3 to 15.5: The verify line is the repo's own `make check` by default, cut at entry 10's limit.
- 15.6 to 15.7: A line already red on main is compared, never failed on its own.
- 15.8 to 15.9: A gate that could not run is unrun, and unrun is red: unknown is never a pass.
- 15.10: A red row is parked with its reason, never retried the same day; a new attempt is a new row with a new id.
- 15.11 to 15.12: A gate red moves the night on; a sitting failure stops it.
- 15.13 to 15.14: An expired login stops the whole run, not one row: the child's uncommitted files stay in its tree, and the next attempt is free.
- 15.15 to 15.18: A usage limit pauses the run and no longer stops it: the turn it ended stands as it is, the child's uncommitted files stay in its tree, a wake armed across the plan's reset re-enters the loop, and the sitting reads its charter's act in flight before it starts anything, so no act is duplicated; agentik-session's launcher, `agentik session run`, restarts a sitting the same way.
- context: One model's own limit pauses only that model's rows (entry 12).
