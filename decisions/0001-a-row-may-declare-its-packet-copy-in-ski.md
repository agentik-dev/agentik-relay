---
adr: 1
title: A row may declare its packet copy-in skipped, and the gate then compares nothing
status: imported
area: Packets
date: 2026-09-25
source: the ar29-fixes-adv17 packet's §15 question, settled as a reversible choice by the portfolio's management sitting 2026-09-25-4 under the owner's fold-and-rewrite prompt, Part A, item 3
---
# ADR 1: A row may declare its packet copy-in skipped, and the gate then compares nothing

## Context
(2026-09-25; the ar29-fixes-adv17 packet's §15 question, settled as a reversible choice by the portfolio's management sitting 2026-09-25-4 under the owner's fold-and-rewrite prompt, Part A, item 3)

## Decision
- 1.0 When a packets source is configured, the gate compares the packet committed under `design/packets/` against the source for every row, and a mismatch or a missing copy reads red. A row that leaves its packet at its source on purpose, as a review row does when its prompt names a path the public-hygiene scan refuses in this repository (the adv-16 precedent, dd8bd3f), declares the copy-in skipped in its queue row; for that row the gate runs no comparison and records the check as skipped. The field's name and its place in the queue schema are the builder's.

## Consequences
