# KAVIRA guide

Incident classes, configuration, the console, the API, and what a verdict does and does not claim.

[Back to the README](../README.md)

## Why KAVIRA

| When this happens | KAVIRA gives you |
| --- | --- |
| The postmortem says "raise the memory limit" and nobody can show it would have worked | A bounded workload under the captured limit, then the same workload with one factor changed |
| A fix ships and the same outage returns next quarter | A regression test that fails on the old condition and passes on the repaired one |
| Three plausible root causes, one afternoon | Competing explanations, each tied to the experiment that would test it, and a verdict from execution |
| The symptom does not reproduce | An honest `not_reproduced`. No repair package is invented |

## Supported classes

| Incident | Experiment | Repair check |
| --- | --- | --- |
| Container OOM | Bounded workload under the captured memory limit | Failures, memory, latency bound |
| Network timeout | Selected delay, jitter, loss, policy, bandwidth cap, reset-after-N-bytes, or slow close on a local listener | Recovery and connectivity |
| Configuration regression | Previous and current configs, same workload | Behavior diff and a regression test |
| Disk pressure | Bounded write workload under the captured volume quota | Failures, written peak, latency bound |
| DNS failure | UDP stub resolver on loopback with injected latency or NXDOMAIN, client with timeout, retries, cache | Timeout, cache or name fix holds |
| Certificate expiry | Throwaway certificates and real loopback TLS handshakes on a virtual clock | Rotation window or interval holds |
| Connection pool exhaustion | Bounded pool of real loopback connections, optional leak | Pool size, acquire timeout or leak fix holds |
| Retry storm | Capacity-limited loopback server, synchronized retries | Jitter (with a cap) holds |

All eight are reconstructed on loopback without root. What each one models, what it leaves out and what is timing-dependent: [docs/CLASSES.md](CLASSES.md).

### Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `KAVIRA_ADMIN_PASSWORD` | `Admin@321` (demo gate) | Password for the `admin` user. Set it to turn the demo gate off |
| `KAVIRA_SESSION_KEY` | built-in dev key | HMAC key for session cookies. Set it on anything reachable by others |
| `KAVIRA_COOKIE_SECURE` | unset | `1` adds the `Secure` flag. Use it behind TLS |

`kavira serve -addr 0.0.0.0:8080` listens beyond loopback and prints a warning if the default password or key is still in use, or if it is serving plain HTTP.

**HTTPS** is built in, standard library only:

```bash
kavira serve -addr :8443 -tls-cert cert.pem -tls-key key.pem          # your certificate
kavira serve -addr :8443 -tls-self-signed ~/.kavira/tls -tls-host 203.0.113.7   # lab: generated once, reused
```

When KAVIRA terminates TLS the session cookie is always `Secure`. A self-signed certificate makes browsers warn once.

## Console

| Page | What it shows |
| --- | --- |
| Overview | Metric band, the seeded examples (compile in one click), and "Compile your own bundle" (paste or upload JSON, 1 MiB max) |
| Incidents | Search, verdict filter, sortable table |
| Evidence | Authority, captured evidence, competing explanations, measurements |
| Experiments | Every arm: factor, change, result, failures, p99, detail, and why the verdict is what it is |
| Repairs | Patch, regression test, reproduce steps. Copy buttons, download `regression_test.json` or the whole package |
| Audit | Hash-chained compile log with a "chain verified" check |

Routes are hash-based (`#/incidents/inc-oom-001/repairs`), so every view is linkable and survives reload.

## API

All `/api/v1` routes except `health` and `session` need the `kavira_session` cookie. Errors are `{"error": "…"}`.

| Method and path | Purpose |
| --- | --- |
| `GET /api/v1/health` | `{ok, product, exact_replay:false, demo_gate}` |
| `GET /api/v1/session` | `{authenticated}`. Never a 401, so a signed-out page load is quiet |
| `POST /api/v1/session` | Sign in with `{username, password}` (JSON only) |
| `POST /api/v1/logout` | Clear the cookie |
| `GET /api/v1/incidents` | Compiled incidents, sorted by ID |
| `GET /api/v1/incidents/{id}` | `{incident, bundle}` |
| `GET /api/v1/incidents/{id}/package.zip` | Repair package zip (only when `repair_held`) |
| `POST /api/v1/compile` | `{"fixture": "oom"}` or a raw evidence bundle (≤ 1 MiB) |
| `GET /api/v1/fixtures` | Embedded examples with class and symptom |
| `GET /api/v1/audit` | Hash-chained log and `chain_ok` |

## Beyond one verdict

`kavira repeat` (reproduction rate with a Wilson interval, `not_reproduced` only after 20 clean runs), `kavira minimize` (delta debugging to the smallest failing input), `kavira postmortem` (a blameless draft that separates demonstrated, captured and hypothesis) and `kavira export` (a before/after `regress.sh`). Also in the console under an incident's **Analyze** tab. See [docs/ANALYSIS.md](ANALYSIS.md); the research behind the choices is in [docs/RESEARCH.md](RESEARCH.md).

## Where it sits

![Where KAVIRA sits](ux/readme-where.jpg)

| Product | Role next to KAVIRA |
| --- | --- |
| [Zyntra](https://github.com/zyvorai/zyvor-zyntra-site) | Rank a human-approved action. KAVIRA does not approve production changes. |
| [Verixa](https://github.com/zyvorai/zyvor-verixa-site) | Rehearse simulated agent actions. KAVIRA runs the isolated workload. |
| [KubeFlight](https://github.com/zyvorai/kubeflight) | Preflight a deploy. KAVIRA reconstructs a failure that already happened. |

Overlap with incident investigation, deterministic replay, and recording debuggers is real. The claim is the exportable reproducer plus the regression test, for the supported classes only.

## Honesty

![What KAVIRA claims](ux/readme-honesty.jpg)

- Runners reconstruct captured conditions. They do not replay production instruction streams.
- Network loss is selected (first N percent of attempts), not a random sample. Jitter, NXDOMAIN and retry jitter are deterministic hashes, not random draws.
- Certificate expiry runs on a virtual clock with throwaway certificates. DNS, pool and retry runs sleep for real, so a run near a timeout boundary can flip.
- Config work cost scales with `batch_size`. It is a bounded stand-in.
- Do not apply a patch to production from this result alone.

## Deploy

KAVIRA is one static binary with the console embedded.

```bash
./scripts/deploy-remote.sh user@host            # build, rsync, systemd user service, HTTPS (self-signed), verify
./scripts/deploy-remote.sh host user --demo     # test host: keep the demo login, like Netra
```

See [deploy/README.md](../deploy/README.md) for the release image, `docker compose`, Kubernetes (kustomize), and how to verify the signed image.
