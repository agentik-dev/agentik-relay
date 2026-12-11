---
adr: 3
title: Two repos at once
status: proposed
area: The orchestrator row
date: 2026-09-29
source: the owner's answer to decision 3, given in the selector, example-mac sitting 2026-09-28-6; design/relay-orchestrator-r1.md
---
# ADR 3: Two repos at once

## Context
(2026-09-29; the owner's answer to decision 3, given in the selector, example-mac sitting 2026-09-28-6; design/relay-orchestrator-r1.md)

The account runs one relay at a time, so a second repository's orchestrator cannot run unattended while one run holds the account's lock. Evidence: `internal/night/pidfile.go` (`PidFile`, `NestedError`, `LockPort`, `AccountPort`, `LockPortBase`, `LockPortSpan`) and `internal/queue/queue.go` (`orchestratorQueueProblems`); `agentik relay run --orchestrate` reads its one queue from the `queue` key of the repository it starts in (`repoConfig` in `cmd/agentik-relay/main.go`).

## Decision
- 3.1 `queue.Validate` MUST report a problem for a second orchestrator row in one queue (`orchestratorQueueProblems`).
- 3.2 `night.PidFile` MUST refuse with `NestedError` while another process holds the account's lock port (`LockPort`: `LockPortBase` 20000 plus the uid modulo `LockPortSpan` 10000).

## Consequences
A contributor who needs a second repository worked in the same window runs it in an attended session, since a second `agentik relay run` on the account is refused.

## Coverage
- 3.1: One orchestrated night serves one repo.
- 3.2: The account's lock allows one relay at a time, so while one repo's orchestrator runs as a night, any other repo's orchestrator stays attended.
