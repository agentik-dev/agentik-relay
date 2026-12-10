---
adr: 13
title: The relay: one child, one worktree, one branch
status: imported
area: The night
date: 2026-09-22
source: portfolio entry 21 from 2026-09-29 until 2026-10-17, moved under agentik-hq entry 4; amended 2026-10-13, the owner's word at 14:15, agentik-r1
---
# ADR 13: The relay: one child, one worktree, one branch

## Context
(2026-09-22; portfolio entry 21 from 2026-09-29 until 2026-10-17, moved under agentik-hq entry 4; amended 2026-10-13, the owner's word at 14:15, agentik-r1)

## Decision
- 13.0 The relay runs unattended, headless Claude Code sittings from a program of rows, one child at a time. Each row runs in its own worktree on a branch named for the row, cut from main, or from an earlier row's branch when rows form a chain the owner merges in order. A row id is one word. The child never pushes (entry 4); the driver reads its ledger line, never its transcript. The driver must show a live view: the rows, the acts as commits land, the live line. The Go relay of this repo, run as `agentik relay`, is the only driver.

## Consequences
