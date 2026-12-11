---
adr: 10
title: The gate's verify time limit
status: proposed
area: The gate
date: 2026-10-10
source: the owner's answer to decision 10, the owner's word in the observer session, 2026-10-10 15:37
---
# ADR 10: The gate's verify time limit

## Context
(2026-10-10; the owner's answer to decision 10, the owner's word in the observer session, 2026-10-10 15:37)

A repository whose full check takes longer than the default was read red with an empty reason, so the limit is the repository's to set and a cut says so. Evidence: `internal/effects/config.go` (`verify_seconds`, `VerifySeconds`, `VerifyLimit`), `internal/effects/effects.go` (`Timeout`, `MaxVerifySeconds`, `Cut`, `SuggestVerifySeconds`), `cmd/agentik-relay/verify.go` (`doctor --verify`, `Suggest`), `internal/gate/gate.go` (`Verify.Limit`, the `verify-cut` detail) and `internal/relay/types.go` (`VerifyCut`).

## Decision
- 10.1 `effects.Config.VerifyLimit` MUST return the config's `verify_seconds` when it is set, and `effects.Timeout` (900 s) when it is unset.
- 10.2 The config loader (`effects.Config.apply`) MUST refuse a `verify_seconds` that is not an integer from 1 to `effects.MaxVerifySeconds` (3600).
- 10.3 For a verify line that exits 0, `agentik relay doctor --verify` MUST suggest the `verify_seconds` that `effects.SuggestVerifySeconds` gives: twice the time taken, rounded up to a whole minute, at least 900 and at most `effects.MaxVerifySeconds`.
- 10.4 `gate.Run` MUST read a verify line cut at its limit red with the reason `verify-cut` (`relay.VerifyCut`) and the detail `verify cut at <n> s`.

## Consequences
A contributor whose repository's full check runs past 900 s measures it with `agentik relay doctor --verify` and sets `verify_seconds` in the repository's relay config.

## Coverage
- 10.1 to 10.2: A repo's relay config may carry its own verify limit; when it is unset, the limit stays 900 s.
- 10.3: `agentik relay doctor --verify` measures the repo's verify line and suggests a limit.
- 10.4: A verify line cut at its limit reads red with a reason that says the line was cut, never with an empty reason.
