---
adr: 6
title: Writes to other repos
status: imported
area: The orchestrator row
date: 2026-09-29
source: the owner's answer to decision 6, given in the selector, example-mac sitting 2026-09-28-6; design/relay-orchestrator-r1.md
---
# ADR 6: Writes to other repos

## Context
(2026-09-29; the owner's answer to decision 6, given in the selector, example-mac sitting 2026-09-28-6; design/relay-orchestrator-r1.md)

## Decision
- 6.0 An orchestrator row writes only its own repo. It reads a sibling repo as plain files and files a cross-repo ask as an intake file in its own `history/sessions/`. Work that writes several repos, such as example-ops's cross-repo moves, stays in an attended sitting.

## Consequences
