<div align="center">

# KAVIRA

[![CI](https://github.com/zyvorai/kavira/actions/workflows/ci.yml/badge.svg)](https://github.com/zyvorai/kavira/actions/workflows/ci.yml)
[![License: Zyvor Production 1.0](https://img.shields.io/badge/License-Zyvor_Production_1.0-1d1d1f.svg)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.26%2B-2997ff)](go.mod)
[![Dependencies](https://img.shields.io/badge/dependencies-0-63e6be)](go.mod)
[![Docs](https://img.shields.io/badge/docs-site-000000)](https://zyvorai.github.io/kavira/)

![KAVIRA: turn an outage into a reproducible test](docs/social/kavira-hero-dark.jpg)

### Turn an outage into a reproducible test, and keep it from returning.

**KAVIRA compiles captured production evidence into an isolated reproducer, one-factor experiments, and a repair package.** The proposer lists competing explanations. Execution decides whether the failure reproduces and whether the repair holds.

**Execution is the verdict** · **Exact replay is not claimed** · **Local-first** · **Zero dependencies** · **Eight incident classes**

🎮 **[Live demo](https://zyvorai.github.io/kavira/demo/)** · 📖 **[Site](https://zyvorai.github.io/kavira/)** · 🚀 **[Quickstart](#quickstart)** · 🔒 **[Security](SECURITY.md)**

</div>

## Why KAVIRA

| When this happens | KAVIRA gives you |
| --- | --- |
| The postmortem says "raise the memory limit" and nobody can show it would have worked | A bounded workload under the captured limit, then the same workload with one factor changed |
| A fix ships and the same outage returns next quarter | A regression test that fails on the old condition and passes on the repaired one |
| Three plausible root causes, one afternoon | Competing explanations, each tied to the experiment that would test it, and a verdict from execution |
| The symptom does not reproduce | An honest `not_reproduced`. No repair package is invented |

## See it

**[Try the live demo](https://zyvorai.github.io/kavira/demo/)**: the real console running in your browser on precompiled results (no server, nothing to install).

![KAVIRA console: compile an example, then walk evidence, experiments, and repairs](docs/ux/kavira-demo.gif)

*Sign in, compile an example, read the evidence, the experiment arms, and the repair package. About 15 seconds, recorded against a real `kavira serve`.*

| Overview | Experiments |
| --- | --- |
| ![Overview](docs/ux/00-overview-light.png) | ![Experiments](docs/ux/03-experiments-light.png) |

| Repairs (dark) | Sign in (390px, dark) |
| --- | --- |
| ![Repairs, dark](docs/ux/04-repairs-dark.png) | ![Login on a phone](docs/ux/07-login-mobile-dark.png) |

The console follows the Zyvor [UX contract](docs/design/UX-CONTRACT.md), shared with Netra: Apple light by default, dark one click away (or follows your OS), keyboard-first (`?` lists the shortcuts), and no horizontal scroll at 390px.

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

All eight are reconstructed on loopback without root. What each one models, what it leaves out and what is timing-dependent: [docs/CLASSES.md](docs/CLASSES.md).

## Quickstart

```bash
git clone https://github.com/zyvorai/kavira.git && cd kavira
make check                                  # gofmt, vet, race tests, build
./bin/kavira compile -d examples -o repairs # or -f examples/oom.json
./bin/kavira test -d repairs --format junit
./bin/kavira summarize -f repairs/inc-oom-001/verdict.json
./bin/kavira serve                          # http://127.0.0.1:8080
```

Sign in as `admin` / `Admin@321`. That pair is the **demo gate**, shared with Netra. It exists only until `KAVIRA_ADMIN_PASSWORD` is set, the login page says so while it is on, and `/api/v1/health` reports `"demo_gate": true`.

**Docker**

```bash
docker build -t kavira .
docker run --rm -p 8080:8080 \
  -e KAVIRA_ADMIN_PASSWORD='choose-a-long-one' \
  -e KAVIRA_SESSION_KEY="$(openssl rand -hex 32)" kavira
```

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

## What a compile does

![How a compile works](docs/ux/readme-how-it-works.jpg)

1. Read the evidence bundle.
2. Propose competing explanations. None of them are authoritative.
3. Run the original condition.
4. If the symptom does not reproduce, stop. No repair package.
5. Change one factor and run the repair arm.
6. Write patch, regression test, measurements, and reproduction instructions only if the repair holds.

Verdicts: `not_reproduced`, `repair_failed`, `repair_held`, `unsupported`.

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

`kavira repeat` (reproduction rate with a Wilson interval, `not_reproduced` only after 20 clean runs), `kavira minimize` (delta debugging to the smallest failing input), `kavira postmortem` (a blameless draft that separates demonstrated, captured and hypothesis) and `kavira export` (a before/after `regress.sh`). Also in the console under an incident's **Analyze** tab. See [docs/ANALYSIS.md](docs/ANALYSIS.md); the research behind the choices is in [docs/RESEARCH.md](docs/RESEARCH.md).

## Where it sits

![Where KAVIRA sits](docs/ux/readme-where.jpg)

| Product | Role next to KAVIRA |
| --- | --- |
| [Zyntra](https://github.com/zyvorai/zyvor-zyntra-site) | Rank a human-approved action. KAVIRA does not approve production changes. |
| [Verixa](https://github.com/zyvorai/zyvor-verixa-site) | Rehearse simulated agent actions. KAVIRA runs the isolated workload. |
| [KubeFlight](https://github.com/zyvorai/kubeflight) | Preflight a deploy. KAVIRA reconstructs a failure that already happened. |

Overlap with incident investigation, deterministic replay, and recording debuggers is real. The claim is the exportable reproducer plus the regression test, for the supported classes only.

## Honesty

![What KAVIRA claims](docs/ux/readme-honesty.jpg)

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

See [deploy/README.md](deploy/README.md) for the release image, `docker compose`, Kubernetes (kustomize), and how to verify the signed image.

## Documentation map

| I want to… | Read |
| --- | --- |
| Understand the design rules of the console | [docs/design/UX-CONTRACT.md](docs/design/UX-CONTRACT.md) |
| Deploy it | [deploy/README.md](deploy/README.md) |
| Report a vulnerability | [SECURITY.md](SECURITY.md) |
| Contribute | [CONTRIBUTING.md](CONTRIBUTING.md), [AGENTS.md](AGENTS.md) |
| See what changed | [CHANGELOG.md](CHANGELOG.md) |
| Regenerate screenshots, the demo GIF, and social images | [docs/README.md](docs/README.md) |

## Maturity

| Area | Status |
| --- | --- |
| Eight incident classes | Working, covered by tests and CI. DNS, certificate, pool and retry-storm runners depend on timing; `kavira repeat` shows how much |
| Console | Working. Browser end-to-end suite runs every route in light, dark, and 390px |
| Auth | Single `admin` user, HMAC cookie. A demo gate, not an identity system |
| State | In memory. A restart clears incidents and the audit log |
| Model-proposed hypotheses | Not in v0. Proposals are rules over the bundle |

## Support

A 30-day trial is available on request from sales@zyvor.dev (a paid evaluation Order at no charge); production and any other use needs a paid Order under the Zyvor Production Licence v2.0. If it helps you, you can donate any amount you like: <https://rzp.io/rzp/utwdYh3>. A donation is voluntary and supports development and maintenance. It is not a purchase: it buys no support, SLA, features, priority or license, and it is not tax-deductible (Zyvor AI Labs Private Limited is a company, not a charity). Support contracts are separate. The software is free. Paid support is the one Zyvor Support meter, per node per year and never stacked per product: Supported INR 59,999 incl. 18% GST in India / USD 600 excl. tax elsewhere (minimum 5 nodes: INR 299,995 / USD 3,000); Supported Plus INR 119,999 / USD 1,200 (minimum INR 599,995 / USD 6,000). Prices: INR incl. 18% GST in India; US dollars excl. tax elsewhere (VAT, GST or sales tax added where applicable). Pay online by UPI, card or netbanking where a buy page exists; international cards work (charged in rupees); or request a US-dollar invoice by bank transfer. Buy / get a quote: https://zyvor.dev/buy. Custom pricing: contact sales@zyvor.dev.

## License

**Free, with no order** ([Kavira Free Use Addendum](FREE-USE-ADDENDUM.md)): evaluate on any number of nodes for 60 days (no production use), or run up to 3 nodes, production included. This applies where other text here says a paid order is needed.

Source-available under the **[Zyvor Production Licence v2.0](LICENSE)** (SPDX `LicenseRef-Zyvor-Production-2.0`; see [NOTICE](NOTICE)). A 30-day trial is available on request from sales@zyvor.dev (a paid evaluation Order at no charge); production and any other use needs a paid Order ([zyvor.dev/buy](https://zyvor.dev/buy)). Copyright 2026 Zyvor AI Labs.

**Price:** INR 49,999 per team per year incl. 18% GST in India; US$504 per team per year excl. tax elsewhere. Buy: [zyvor.dev/buy](https://zyvor.dev/buy). Orders of USD 5,000 or more and quotes are invoiced in USD through Skydo.

<div align="center">

**Turn an outage into a reproducible test.** · [Docs](https://zyvorai.github.io/kavira/) · [Quickstart](#quickstart) · [Security](SECURITY.md)

</div>
