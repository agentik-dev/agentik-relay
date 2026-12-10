---
adr: 7
title: Notices keep quiet hours
status: imported
area: The orchestrator row
date: 2026-09-29
source: the owner's answer to decision 7, the owner's word in the selector, example-mac sitting 2026-09-28-6
---
# ADR 7: Notices keep quiet hours

## Context
(2026-09-29; the owner's answer to decision 7, the owner's word in the selector, example-mac sitting 2026-09-28-6)

## Decision
- 7.0 Notices keep quiet hours, not nights: the config names a quiet window (the owner's is 21:00 to 07:00, America/Los_Angeles), and a notice raised inside it goes to the log only. When the window ends and the run is still going, one catch-up notice gives the count of those held, never their text; outside the window, an unattended run notifies as it goes, whatever the hour it started. An orchestrated run refuses to start with no ntfy topic unless it is started with `--no-notify`, which keeps every notice of that run in its log.

## Consequences
