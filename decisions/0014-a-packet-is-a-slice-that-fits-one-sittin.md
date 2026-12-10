---
adr: 14
title: A packet is a slice that fits one sitting
status: imported
area: Packets
date: 2026-09-24
source: portfolio entry 22 from 2026-09-29 until 2026-10-17, its relay share moved under agentik-hq entry 4, its helpers clause merged into a private ledger's entry 9
---
# ADR 14: A packet is a slice that fits one sitting

## Context
(2026-09-24; portfolio entry 22 from 2026-09-29 until 2026-10-17, its relay share moved under agentik-hq entry 4, its helpers clause merged into a private ledger's entry 9)

## Decision
- 14.0 A packet is a small, finishable slice with an acceptance table; about four acts fit one builder. Each target repo is the home of its own queue and its own packets, as the Go relay is designed. The builder's copy-in at its first act, the skipped copy-in a row may declare, and the one packet-writer sitting left, for a packet that needs the target repo's toolchain first, are entries 2 and 1.

## Consequences
