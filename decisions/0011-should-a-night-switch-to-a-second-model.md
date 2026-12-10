---
adr: 11
title: Should a night switch to a second model when one model's limit is hit
status: imported
area: Usage limits
date: 2026-10-12
source: the owner's answer to decision 11, the owner's word in the observer session, 2026-10-12, entered 03:18
---
# ADR 11: Should a night switch to a second model when one model's limit is hit

## Context
(2026-10-12; the owner's answer to decision 11, the owner's word in the observer session, 2026-10-12, entered 03:18)

## Decision
- 11.0 A repo's relay config may name `limit_fallback_model`; when it is unset, nothing changes. When it is set, a row stopped by its own model's limit continues at once on that model, in its own tree (packet 7). Only a less critical repo sets it; example-app never does.

## Consequences
