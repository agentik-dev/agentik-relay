---
adr: 8
title: The guard's shell reader
status: imported
area: The guards
date: 2026-09-30
source: the owner's answer to decision 8, the owner's word in the observer session, 2026-09-30 21:00
---
# ADR 8: The guard's shell reader

## Context
(2026-09-30; the owner's answer to decision 8, the owner's word in the observer session, 2026-09-30 21:00)

## Decision
- 8.0 Inside a relay row, the guard parses each Bash command with the mvdan.cc/sh Go library and judges every command in the syntax tree. A line the parser rejects is denied inside a row, and so is a zsh-only spelling the parser does not know. agentik-relay takes mvdan.cc/sh as its first outside dependency. The hand-written reader in internal/hooks/guards.go is replaced by packets that follow a design record with one refuter round; until they land, the reader stays as AR44 left it and takes no further patch.

## Consequences
