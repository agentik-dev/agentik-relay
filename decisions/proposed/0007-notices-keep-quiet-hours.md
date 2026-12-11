---
adr: 7
title: Notices keep quiet hours
status: proposed
area: The orchestrator row
date: 2026-09-29
source: the owner's answer to decision 7, the owner's word in the selector, example-mac sitting 2026-09-28-6
---
# ADR 7: Notices keep quiet hours

## Context
(2026-09-29; the owner's answer to decision 7, the owner's word in the selector, example-mac sitting 2026-09-28-6)

Notices sent at any hour woke the owner, and a run's start time says nothing about when its notices arrive. The quiet window is not built: the config has no key for it (the keys `effects.Config.apply` reads in `internal/effects/config.go`: `tmux`, `allowed_tools`, `queue`, `merge`, `enabled`, `packets`, `verify_seconds`, `caffeinate`, `band`, `ntfy`), no constant holds its hours, and no catch-up notice exists in `internal/effects/notify.go`; `effects.Notices` gives a priority only. Evidence for what is built: `orchestrateRefusalFor` and the wiring of `effects.LogNotify` and `effects.Ntfy` in `cmd/agentik-relay/main.go`.

## Decision
- 7.1 `agentik-relay run --orchestrate` MUST refuse to start when the config lacks `ntfy.url` or `ntfy.topic`, unless `--no-notify` is given (`orchestrateRefusalFor`).
- 7.2 With `--no-notify`, `agentik-relay run` MUST send every notice only to the run's log through `effects.LogNotify`.

## Consequences
A contributor who starts an orchestrated run configures `ntfy.url` and `ntfy.topic`, or starts it with `--no-notify` and reads its notices in the log.

## Coverage
- context: Notices keep quiet hours, not nights: the config names a quiet window (the owner's is 21:00 to 07:00, America/Los_Angeles), and a notice raised inside it goes to the log only.
- context: When the window ends and the run is still going, one catch-up notice gives the count of those held, never their text; outside the window, an unattended run notifies as it goes, whatever the hour it started.
- 7.1 to 7.2: An orchestrated run refuses to start with no ntfy topic unless it is started with `--no-notify`, which keeps every notice of that run in its log.
