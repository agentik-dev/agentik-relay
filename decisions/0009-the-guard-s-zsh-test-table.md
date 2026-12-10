---
adr: 9
title: The guard's zsh test table
status: imported
area: The guards
date: 2026-10-10
source: the owner's answer to decision 9, the owner's word in the observer session, 2026-10-10 15:37
---
# ADR 9: The guard's zsh test table

## Context
(2026-10-10; the owner's answer to decision 9, the owner's word in the observer session, 2026-10-10 15:37)

## Decision
- 9.0 The owner writes the table of about twenty zsh-only spellings, each shown read or denied, in one test file and at a time of the owner's choosing; no helper writes it, because Claude Code's safety check stops a helper that composes those lines. The tree reader (AR46, merged at 98f488c) stays live meanwhile, and the table stays an open risk in design/guard-parser-r1.md. Packet 3, which deletes the hand-written reader, waits for the table.

## Consequences
