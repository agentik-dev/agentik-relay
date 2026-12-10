---
adr: 15
title: The gate, and what a red row does
status: imported
area: The gate
date: 2026-09-22
source: and 2026-09-23, two entries merged 2026-09-29; portfolio entry 23 until 2026-10-17, moved under agentik-hq entry 4; amended 2026-10-11, the owner's word of 2026-10-10 21:06: a usage limit pauses the run; amended 2026-10-12 by entry 12
---
# ADR 15: The gate, and what a red row does

## Context
(2026-09-22 and 2026-09-23, two entries merged 2026-09-29; portfolio entry 23 until 2026-10-17, moved under agentik-hq entry 4; amended 2026-10-11, the owner's word of 2026-10-10 21:06: a usage limit pauses the run; amended 2026-10-12 by entry 12)

## Decision
- 15.0 A child whose result is an error is red. Otherwise the row is green only when three checks hold: the child made a commit, its tree is clean, and the verify line is green or exits as its baseline on main did. The verify line is the repo's own `make check` by default, cut at entry 10's limit. A line already red on main is compared, never failed on its own. A gate that could not run is unrun, and unrun is red: unknown is never a pass. A red row is parked with its reason, never retried the same day; a new attempt is a new row with a new id. A gate red moves the night on; a sitting failure stops it. An expired login stops the whole run, not one row: the child's uncommitted files stay in its tree, and the next attempt is free. A usage limit pauses the run and no longer stops it: the turn it ended stands as it is, the child's uncommitted files stay in its tree, a wake armed across the plan's reset re-enters the loop, and the sitting reads its charter's act in flight before it starts anything, so no act is duplicated; agentik-session's launcher, `agentik session run`, restarts a sitting the same way. One model's own limit pauses only that model's rows (entry 12).

## Consequences
