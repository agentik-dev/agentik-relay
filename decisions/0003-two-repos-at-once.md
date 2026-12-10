---
adr: 3
title: Two repos at once
status: imported
area: The orchestrator row
date: 2026-09-29
source: the owner's answer to decision 3, given in the selector, example-mac sitting 2026-09-28-6; design/relay-orchestrator-r1.md
---
# ADR 3: Two repos at once

## Context
(2026-09-29; the owner's answer to decision 3, given in the selector, example-mac sitting 2026-09-28-6; design/relay-orchestrator-r1.md)

## Decision
- 3.0 One orchestrated night serves one repo. The account's lock allows one relay at a time, so while one repo's orchestrator runs as a night, any other repo's orchestrator stays attended.

## Consequences
