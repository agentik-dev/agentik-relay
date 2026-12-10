---
adr: 10
title: The gate's verify time limit
status: imported
area: The gate
date: 2026-10-10
source: the owner's answer to decision 10, the owner's word in the observer session, 2026-10-10 15:37
---
# ADR 10: The gate's verify time limit

## Context
(2026-10-10; the owner's answer to decision 10, the owner's word in the observer session, 2026-10-10 15:37)

## Decision
- 10.0 A repo's relay config may carry its own verify limit; when it is unset, the limit stays 900 s. `agentik relay doctor --verify` measures the repo's verify line and suggests a limit. A verify line cut at its limit reads red with a reason that says the line was cut, never with an empty reason.

## Consequences
