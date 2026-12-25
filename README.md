<div align="center">

<img src="docs/assets/hero.svg" width="100%" alt="KAVIRA: turn outages into reproducible tests. Execution is the verdict.">

[![CI](https://github.com/zyvorai/kavira/actions/workflows/ci.yml/badge.svg)](https://github.com/zyvorai/kavira/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/zyvorai/kavira?label=release&color=0071e3)](https://github.com/zyvorai/kavira/releases)
[![License: Zyvor Production Licence v2.0](https://img.shields.io/badge/license-Zyvor_Production_Licence_v2.0-0071e3)](LICENSE)

[Quickstart](#quickstart) &nbsp;·&nbsp; [Live demo](https://zyvorai.github.io/kavira/demo/) &nbsp;·&nbsp; [Guide](docs/guide.md) &nbsp;·&nbsp; [Security](SECURITY.md)

</div>

<p align="center"><b>Do not argue about the root cause. Reproduce it.</b></p>

KAVIRA compiles captured production evidence into an isolated reproducer, one-factor experiments, and a repair package. The proposer lists competing explanations. Execution decides whether the failure reproduces and whether the repair holds. Exact replay is not claimed.

![KAVIRA console: compile an example, then walk evidence, experiments, and repairs](docs/ux/kavira-demo.gif)

*Recorded against a real `kavira serve`.*

## Quickstart

Build the latest release tag (`main` carries unreleased work). You need Go 1.26 or later.

```bash
git clone --branch v0.2.0 https://github.com/zyvorai/kavira.git && cd kavira
make build
./bin/kavira compile -d examples -o repairs # or -f examples/oom.json
./bin/kavira test -d repairs --format junit
./bin/kavira summarize -f repairs/inc-oom-001/verdict.json
./bin/kavira serve                          # http://127.0.0.1:8080
```

Sign in as `admin` / `Admin@321`. That pair is the **demo gate**, shared with Netra. It exists only until `KAVIRA_ADMIN_PASSWORD` is set, the login page says so while it is on, and `/api/v1/health` reports `"demo_gate": true`.

Prebuilt binaries are on the [releases page](https://github.com/zyvorai/kavira/releases); Docker and deployment are in the [guide](docs/guide.md#deploy) and [deploy/README.md](deploy/README.md).

## What you get

<table>
<tr>
<td width="33%" valign="top">

**Eight incident classes**

Container OOM, network timeout, configuration regression, disk pressure, DNS failure, certificate expiry, pool exhaustion and retry storm, on loopback without root. [Classes](docs/CLASSES.md)

</td>
<td width="33%" valign="top">

**A verdict from execution**

`not_reproduced`, `repair_failed`, `repair_held` or `unsupported`. No repair package is invented for a symptom that does not reproduce.

</td>
<td width="33%" valign="top">

**Repair package**

Patch, regression test, measurements and reproduction instructions, only if the repair holds.

</td>
</tr>
<tr>
<td width="33%" valign="top">

**Deeper analysis**

Reproduction rate, input minimizing, a postmortem draft and a `regress.sh` export. [Analysis](docs/ANALYSIS.md)

</td>
<td width="33%" valign="top">

**Console and API**

A web console with a hash-chained audit log, and a JSON API. [Guide](docs/guide.md#api)

</td>
<td width="33%" valign="top">

**One static binary**

The console is embedded; HTTPS is built in.

</td>
</tr>
</table>

## How it works

![How a compile works](docs/ux/readme-how-it-works.jpg)

A compile reads the evidence bundle, proposes explanations (none authoritative), runs the original condition, then changes one factor and runs the repair arm.

## Maturity

| Area | Status |
| --- | --- |
| Eight incident classes | Working, covered by tests and CI. DNS, certificate, pool and retry-storm runners depend on timing; `kavira repeat` shows how much |
| Console | Working. Browser end-to-end suite runs every route in light, dark, and 390px |
| Auth | Single `admin` user, HMAC cookie. A demo gate, not an identity system |
| State | In memory. A restart clears incidents and the audit log |
| Model-proposed hypotheses | Not in v0. Proposals are rules over the bundle |

## Documentation

| Topic | Pages |
|---|---|
| Use | [Guide](docs/guide.md) · [Classes](docs/CLASSES.md) · [Analysis](docs/ANALYSIS.md) |
| Run | [Deployment](deploy/README.md) · [Security](SECURITY.md) |
| Design | [UX contract](docs/design/UX-CONTRACT.md) · [Research](docs/RESEARCH.md) · [Regenerate screenshots](docs/README.md) |
| Project | [Changelog](CHANGELOG.md) · [Contributing](CONTRIBUTING.md) · [Agents](AGENTS.md) |

## Licence

**Free** on up to 3 nodes for your own use, production included.\
**Free to evaluate** for 60 days on any number of nodes (not for production).\
**Anything else** needs a paid order: [pricing](https://zyvor.dev/pricing) · sales@zyvor.dev

Source-available under the [Zyvor Production Licence v2.0](LICENSE) with the
[Free Use Addendum](FREE-USE-ADDENDUM.md). Those files are the terms; this is a summary.
Earlier releases keep the licence they shipped with.
