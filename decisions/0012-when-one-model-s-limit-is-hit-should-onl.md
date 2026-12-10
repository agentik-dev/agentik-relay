---
adr: 12
title: When one model's limit is hit, should only that model's rows pause
status: imported
area: Usage limits
date: 2026-10-12
source: the owner's answer to decision 12, the owner's word in the observer session, 2026-10-12, entered 03:18
---
# ADR 12: When one model's limit is hit, should only that model's rows pause

## Context
(2026-10-12; the owner's answer to decision 12, the owner's word in the observer session, 2026-10-12, entered 03:18)

## Decision
- 12.0 When one model's own limit is hit and names its reset, only that model's rows pause; rows on other models keep running, and the paused rows continue at the reset (packet AR71). The five-hour window's limit still pauses the whole night, as the owner ruled on 10-10. Entry 15 carries this sentence, by citation.

## Consequences
