---
adr: 16
title: How a row and a night stop
status: imported
area: The night
date: 2026-09-23
source: 2026-09-25 and 2026-09-28, three entries merged 2026-09-29; portfolio entry 24 until 2026-10-17, moved under agentik-hq entry 4; amended 2026-09-29, the owner's word in the selector, given with entry 7
---
# ADR 16: How a row and a night stop

## Context
(2026-09-23, 2026-09-25 and 2026-09-28, three entries merged 2026-09-29; portfolio entry 24 until 2026-10-17, moved under agentik-hq entry 4; amended 2026-09-29, the owner's word in the selector, given with entry 7)

## Decision
- 16.0 A classifier refusal is final for the run. When the auto-mode classifier refuses an act, such as a merge, the orchestrator never retries or routes around it. The act becomes the owner's, and dependent rows chain from the refused row's branch as their base. The ceiling kill is for runaway tasks. A relay child is asked to stop at 90% of its row's context ceiling, so it lands the act in flight. The hard kill comes at 120% of the ceiling or later. Each exit records what would tune the kill; it is tuned from those records, never made more rigid. A night's stops and questions go to its log, and the owner reads them in the morning. An ntfy topic is optional, and the owner is not notified overnight (entry 7).

## Consequences
