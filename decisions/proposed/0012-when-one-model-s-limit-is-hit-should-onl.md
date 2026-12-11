---
adr: 12
title: When one model's limit is hit, should only that model's rows pause
status: proposed
area: Usage limits
date: 2026-10-12
source: the owner's answer to decision 12, the owner's word in the observer session, 2026-10-12, entered 03:18
---
# ADR 12: When one model's limit is hit, should only that model's rows pause

## Context
(2026-10-12; the owner's answer to decision 12, the owner's word in the observer session, 2026-10-12, entered 03:18)

One model's own limit leaves the account's other models free, so pausing every row for it wastes the run; the account's five-hour window binds every model, so its limit still pauses all rows. Evidence: `pauseFor` in `internal/night/pause.go` gives a pause on a `stream.KindModel` limit the limit's `Scope` and any other pause an empty one; `ofModel` matches a row's model against that word; in `night.Run` (`internal/night/night.go`) `widen` takes the hit's scope, `holdRunning` with `inScope` kills and pauses only the running rows in it, and `PickIn`'s `Hold` keeps rows in it from starting. A model's limit with no reset stops the run, and one whose wake the run cannot reach shelves that model's rows to the run's end (`late` in `pauseFor`).

## Decision
- 12.1 `pauseFor` MUST set a pause's `Scope` to the limit's `Scope` when the limit's `Kind` is `stream.KindModel` and it names a reset.
- 12.2 `ofModel` MUST report a row's model as in a scope word only when the model, lowered and cut at every rune that is not a letter or digit, holds that word as one piece, or when the scope is empty.
- 12.3 `night.Run` MUST kill and pause only the running rows that `inScope` reports in a model pause's scope, and keep the other rows running.
- 12.4 `night.Run` MUST NOT start a row that `inScope` reports in the paused scope while the run is paused.
- 12.5 `pauseFor` MUST set the wake of a limit that names a reset to that reset plus `WakeSlack` (2 minutes).
- 12.6 `pauseFor` MUST leave `Scope` empty for a `stream.KindWindow` limit, so that its pause holds every row.

## Consequences
A contributor who adds a limit kind decides its scope in `pauseFor` and keeps the window's pause unscoped; a test of a model's pause runs one row on the limited model and one on another.

## Coverage
- 12.1 to 12.5: When one model's own limit is hit and names its reset, only that model's rows pause; rows on other models keep running, and the paused rows continue at the reset (packet AR71).
- 12.6: The five-hour window's limit still pauses the whole night, as the owner ruled on 10-10.
- context: Entry 15 carries this sentence, by citation.
