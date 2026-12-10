---
adr: 5
title: The owner's answers during a night
status: imported
area: The orchestrator row
date: 2026-09-29
source: the owner's answer to decision 5, given in the selector, example-mac sitting 2026-09-28-6; design/relay-orchestrator-r1.md
---
# ADR 5: The owner's answers during a night

## Context
(2026-09-29; the owner's answer to decision 5, given in the selector, example-mac sitting 2026-09-28-6; design/relay-orchestrator-r1.md)

## Decision
- 5.0 While a night runs, the owner answers with `agentik relay words "<text>"`, which only the owner's terminal may run: a row and a helper are refused. The next orchestrator sitting receives the text and records it with `agentik decisions answer`. Stopping the night, answering in the file, committing and starting again always works too.

## Consequences
