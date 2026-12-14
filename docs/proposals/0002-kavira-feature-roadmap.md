# Proposal 0002: Kavira Feature Roadmap (v0.3+)

**Status:** Draft for discussion  
**Author:** Planning pass (2026-12-14)  
**Related:** [0001-kavira-incident-compiler.md](0001-kavira-incident-compiler.md), [RESEARCH.md](../RESEARCH.md), [CLASSES.md](../CLASSES.md), [ANALYSIS.md](../ANALYSIS.md)

## Goal

Turn the current solid v0.2 (eight incident classes, console, repeat/minimize/postmortem/export, zero dependencies) into a tool that is still local-first and execution-authoritative, but is easier to feed real evidence into and survives restarts. Every feature below must preserve:

- **Execution is the verdict.** Hypotheses (rules or later model suggestions) never become a verdict by themselves.
- **Exact replay is never claimed.** Copy stays "reconstructed". `exact_replay` stays `false`.
- **No repair package unless the repair held.**
- **Zero new Go dependencies.** Stay on the standard library.
- **Hostile-input bounds.** Any new path that allocates, sleeps, dials or writes must be bounded before it runs.
- **Do not apply a patch to production from a Kavira result alone.**

## Current maturity (from README)

| Area | Status |
| --- | --- |
| Eight incident classes | Working, covered by tests and CI |
| Console + e2e | Working |
| Auth | Single `admin` user + demo gate |
| State | In memory. Restart clears incidents and the audit log |
| Hypotheses | Rules over the bundle only. Model-proposed hypotheses are explicitly out of v0 |

## Proposed features (ranked)

Ranking criteria (same spirit as RESEARCH.md): (1) strengthens "execution is the verdict", (2) cannot be made to overclaim, (3) stays zero-dependency and local-first, (4) effort vs value for users who already have an outage.

### 1. Persistent state (high)

**Problem:** A restart loses every compiled incident and the hash-chained audit log. Useful for a demo or short session, painful for a real investigation that spans hours or a team hand-off.

**Proposal:**
- On-disk store under a configurable directory (default `~/.kavira/state` or next to the binary).
- Incidents and the audit log written as plain JSON (or JSONL for the audit chain) using only `encoding/json` and the filesystem.
- Startup reloads the store; graceful shutdown flushes.
- Still single-process, still one replica. No distributed consensus.
- Audit hash chain continues to be verifiable after reload.
- Bounded size / rotation so a hostile or long-running process cannot fill the disk (document the limit).

**Why it fits:** Pure execution results are still the only source of verdicts. Persistence just keeps the measured packages.

**Out of scope for this item:** Multi-writer, SQLite, or any CGO.

### 2. Evidence ingestion helpers (high)

**Problem:** Authoring a correct evidence bundle by hand is the main friction. RESEARCH.md already ranked "trace-to-bundle ingestion" as the top unbuilt idea.

**Proposal (stdlib only, incremental):**
- New CLI subcommands or flags that accept common artifacts and emit a valid bundle JSON:
  - OpenTelemetry / Jaeger / Tempo span export (JSON) → extract service, latency, error spans, and map to `network_timeout` or a new latency class where the numbers fit.
  - Container `inspect` / cgroup memory.stat + OOM killer logs → `container_oom` bundle.
  - Simple Prometheus range query result or a metric snapshot → disk or memory pressure hints.
  - Journalctl or plain text log excerpts with timestamps → optional `timeline` field.
- Output is always a *proposal* of a bundle. The user reviews it, then runs `kavira compile`. Never auto-compile from raw telemetry.
- Clear "captured, not verified" labels in the generated bundle and in the console.

**Why it fits:** Removes the manual step without claiming that the generated bundle is a faithful production replay. Execution still decides.

**First slice:** One or two high-value importers (OOM from cgroup/inspect, or a minimal OTEL span → network/latency bundle) plus docs and an example.

### 3. Optional model-proposed hypotheses (medium)

**Problem:** Today hypotheses are only the deterministic rules in `internal/hypotheses`. The product promise already says "the proposer lists competing explanations." A later model could list more of them.

**Proposal:**
- Keep the existing rule-based proposer as the default and always-on path.
- Define a small, documented interface (or a sidecar process / external command) that can emit additional hypothesis objects in the same shape the compiler already consumes.
- Any model-suggested hypothesis is labelled `hypothesis` (never `demonstrated`) and is only tested if the user or the compiler elects to run the corresponding one-factor experiment.
- No network call inside the kavira binary itself. If an LLM is used, it is an external tool the user invokes, and its output is treated as untrusted text that is escaped and bounded.
- Execution remains the only source of a verdict.

**Why it fits:** Explicitly matches the language already in proposal 0001 and the README maturity table. Does not weaken the "execution is the verdict" rule.

### 4. Notification on repair_held (medium)

**Problem:** After a repair holds, a human still has to notice the result.

**Proposal:**
- Optional webhook (or simple HTTP POST) fired only when the verdict is `repair_held`.
- Payload is the existing repair package summary (or a subset). Uses `net/http` from the standard library.
- Configurable URL via flag or env; disabled by default.
- Never includes the raw evidence bundle if it might contain secrets; document what is sent.
- Still does not apply any patch itself.

### 5. Additional incident classes (medium, selective)

**Problem:** Eight classes cover the common resource and config cases. A few more would broaden usefulness without leaving the loopback / no-root constraint.

**Candidates that stay inside the existing boundaries** (see CLASSES.md rejected list for what we will not do):
- CPU throttling / cgroup cpu.max reconstruction (bounded busy-loop under a captured quota).
- Simple latency under concurrent load (extend the network or pool class).
- Certificate hostname mismatch or basic TLS config regression (already have expiry; this is a one-factor config arm).

Each new class still needs: validator, runner, compiler template, hypothesis, minimize support, example + fixture, console label, bounds, and a row in CLASSES.md. Prefer quality over quantity.

### 6. Console and workflow polish (lower)

- Bulk compile from the console (already possible via CLI `-d`).
- History of recent compiles that survives a page reload (depends on persistent state).
- Export a compile result as a GitHub issue body or a Markdown ticket.
- Slightly richer Analyze tab once persistence and ingestion exist.

## Non-goals (reaffirmed)

- Exact record-replay (rr / Pernosco style).
- Live fault injection into production or a shared cluster.
- Goroutine or fd exhaustion that affects the whole process.
- Any new third-party Go dependency.
- Claiming a root cause that execution did not demonstrate.

## Suggested sequencing

1. Persistent state (unblocks real use beyond a single session).
2. One evidence ingestion helper + docs (biggest friction reduction).
3. Webhook on `repair_held` (small, high leverage).
4. Model-hypothesis interface (document + stub so external tools can plug in).
5. Next incident class only after the above are stable.

## Open questions

- Preferred on-disk format and default location for persistent state?
- Which telemetry source should the first importer target (cgroup OOM vs OTEL spans vs something else)?
- Should the webhook be in-process or an external command the user supplies?

---

This roadmap keeps Kavira's identity intact while addressing the two practical gaps that matter most once the core compiler works: feeding it evidence, and keeping the results.
