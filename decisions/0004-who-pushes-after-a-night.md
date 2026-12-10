---
adr: 4
title: Who pushes after a night
status: imported
area: The orchestrator row
date: 2026-09-29
source: the owner's answer to decision 4, given in the selector, example-mac sitting 2026-09-28-6; design/relay-orchestrator-r1.md
---
# ADR 4: Who pushes after a night

## Context
(2026-09-29; the owner's answer to decision 4, given in the selector, example-mac sitting 2026-09-28-6; design/relay-orchestrator-r1.md)

## Decision
- 4.0 After an orchestrated night's merges, the relay runs the repo's full check in a linked worktree of the root and, when the row says `push: main`, pushes main through the repo's pre-push gate. A relay child still never pushes.

## Consequences
