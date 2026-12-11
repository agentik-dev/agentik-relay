---
adr: 8
title: The guard's shell reader
status: proposed
area: The guards
date: 2026-09-30
source: the owner's answer to decision 8, the owner's word in the observer session, 2026-09-30 21:00
---
# ADR 8: The guard's shell reader

## Context
(2026-09-30; the owner's answer to decision 8, the owner's word in the observer session, 2026-09-30 21:00)

Three review rounds found shapes that hid a `git push` or a `agentik-relay run` from the hand-written reader, so the guard reads each command through a real shell parser instead. Evidence: `internal/hooks/treereader.go` (`treeSegments`, `dialects`, `parse`), `internal/hooks/guards.go` (`segments`, `Segments`, `Unreadable`, `unreadMark`, the row's guard set), `go.mod`; the hand-written reader is kept unreached as `handSegments` in `internal/hooks/guards.go`, and the design record is `design/guard-parser-r1.md`.

## Decision
- 8.1 `hooks.segments` MUST read each Bash command through `treeSegments`, which parses it with `mvdan.cc/sh/v3/syntax` under each grammar of `dialects` (`syntax.LangBash` and `syntax.LangZsh`).
- 8.2 In a row (`RELAY_ROW` set), the `hooks.Unreadable` guard MUST deny a command the reader marks `unreadMark`, as it marks a line that either grammar of `dialects` fails to parse.
- 8.3 The module in `go.mod` MAY require `mvdan.cc/sh/v3` as an outside dependency.

## Consequences
A contributor who changes how a command is read changes `treeSegments` and its tests, never `handSegments`.

## Coverage
- 8.1: Inside a relay row, the guard parses each Bash command with the mvdan.cc/sh Go library and judges every command in the syntax tree.
- 8.2: A line the parser rejects is denied inside a row, and so is a zsh-only spelling the parser does not know.
- 8.3: agentik-relay takes mvdan.cc/sh as its first outside dependency.
- context: The hand-written reader in internal/hooks/guards.go is replaced by packets that follow a design record with one refuter round; until they land, the reader stays as AR44 left it and takes no further patch.
