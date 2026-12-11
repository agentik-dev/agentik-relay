---
adr: 16
title: How a row and a night stop
status: proposed
area: The night
date: 2026-09-23
source: 2026-09-25 and 2026-09-28, three entries merged 2026-09-29; portfolio entry 24 until 2026-10-17, moved under agentik-hq entry 4; amended 2026-09-29, the owner's word in the selector, given with entry 7
---
# ADR 16: How a row and a night stop

## Context
(2026-09-23, 2026-09-25 and 2026-09-28, three entries merged 2026-09-29; portfolio entry 24 until 2026-10-17, moved under agentik-hq entry 4; amended 2026-09-29, the owner's word in the selector, given with entry 7)

A row stops before it overruns its context so that it lands the act in flight, the hard kill only catches a runaway, and the owner learns of stops and questions from the run's ledger rather than by being woken. Evidence: `RunRow` in `internal/night/run.go` writes the soft request (`hooks.SoftPath`) and the `soft` line at `SoftLine`, kills with `CeilingKill` at `HardCap` (SIGTERM, then SIGKILL after `KillGrace`), and writes the `Tune` record in the `exit` line; `night.Run` writes the `stop` line as the run ends and a `question` line when `OPEN-QUESTIONS.md` (`OpenQuestionsFile`) gains an open question in an orchestrated run; `agentik relay run` in `cmd/agentik-relay/main.go` always sends notices to the log (`LogNotify`) and adds `Ntfy` only with both `ntfy.url` and `ntfy.topic`. No code reads an auto-mode classifier's refusal: the first three sentences of the entry bind the orchestrator's conduct, and the queue's `base` key is how a dependent row takes a refused row's branch.

## Decision
- 16.1 `RunRow` MUST write the soft request at `hooks.SoftPath` and a `soft` line once the child's context reaches `SoftLine` (0.9) of the row's context ceiling.
- 16.2 `RunRow` MUST kill the child with the reason `CeilingKill` once its context reaches `HardCap` (1.2) of the row's context ceiling.
- 16.3 `RunRow` MUST send SIGTERM when it kills a child and SIGKILL only if the child has not exited `KillGrace` (30 seconds) later.
- 16.4 `RunRow` MUST write in each `exit` line a `tune` record holding `soft_turn`, `commit_turn`, `context_exit` and `killed`.
- 16.5 `night.Run` MUST write a `stop` line holding the run's `reason` and `detail` to the run's ledger when the run ends without an internal error.
- 16.6 `agentik relay run` MUST send notices to `ntfy` only when the config names both `ntfy.url` and `ntfy.topic` and `--no-notify` is absent.

## Consequences
A contributor who changes `SoftLine`, `HardCap` or `KillGrace` reads the `tune` records of past exits first and never lowers `HardCap`; a new stop reason is written to the `stop` line, never only to a notice.

## Coverage
- preference: A classifier refusal is final for the run.
- preference: When the auto-mode classifier refuses an act, such as a merge, the orchestrator never retries or routes around it.
- preference: The act becomes the owner's, and dependent rows chain from the refused row's branch as their base.
- context: The ceiling kill is for runaway tasks.
- 16.1: A relay child is asked to stop at 90% of its row's context ceiling, so it lands the act in flight.
- 16.2 to 16.3: The hard kill comes at 120% of the ceiling or later.
- 16.4: Each exit records what would tune the kill; it is tuned from those records, never made more rigid.
- 16.5: A night's stops and questions go to its log, and the owner reads them in the morning.
- 16.6: An ntfy topic is optional, and the owner is not notified overnight (entry 7).
