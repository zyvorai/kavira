<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/social/kavira-banner-dark.png">
  <img src="docs/social/kavira-banner-light.png" width="840" alt="KAVIRA: turn outages into reproducible tests. Execution is the verdict.">
</picture>

[![CI](https://github.com/zyvorai/kavira/actions/workflows/ci.yml/badge.svg)](https://github.com/zyvorai/kavira/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/zyvorai/kavira?label=release&color=0071e3)](https://github.com/zyvorai/kavira/releases)
[![License: Zyvor Production Licence v2.0](https://img.shields.io/badge/license-Zyvor_Production_Licence_v2.0-0071e3)](LICENSE)

[Quickstart](#quickstart) &nbsp;·&nbsp; [Live demo](https://zyvorai.github.io/kavira/demo/) &nbsp;·&nbsp; [Guide](docs/guide.md) &nbsp;·&nbsp; [Security](SECURITY.md)

</div>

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

| Feature | What it does |
|---|---|
| **Eight incident classes** | Container OOM, network timeout, configuration regression, disk pressure, DNS failure, certificate expiry, pool exhaustion and retry storm, on loopback without root. [Classes](docs/CLASSES.md) |
| **A verdict from execution** | `not_reproduced`, `repair_failed`, `repair_held` or `unsupported`. No repair package is invented for a symptom that does not reproduce. |
| **Repair package** | Patch, regression test, measurements and reproduction instructions, only if the repair holds. |
| **Deeper analysis** | Reproduction rate, input minimizing, a postmortem draft and a `regress.sh` export. [Analysis](docs/ANALYSIS.md) |
| **Console and API** | A web console with a hash-chained audit log, and a JSON API. [Guide](docs/guide.md#api) |
| **One static binary** | The console is embedded; HTTPS is built in. |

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

## Support

Under the [Free Use Addendum](FREE-USE-ADDENDUM.md), evaluation is free for 60 days on any number of nodes (no production use), and use on up to 3 nodes for your own internal operations, production included, is free; beyond that a paid Order is needed. If it helps you, you can donate any amount you like: <https://rzp.io/rzp/utwdYh3>. A donation is voluntary and supports development and maintenance. It is not a purchase: it buys no support, SLA, features, priority or license, and it is not tax-deductible (Zyvor AI Labs Private Limited is a company, not a charity). Support contracts are separate. The software is free. Paid support is the one Zyvor Support meter, per node per year and never stacked per product: Supported INR 59,999 incl. 18% GST in India / USD 600 excl. tax elsewhere (minimum 5 nodes: INR 299,995 / USD 3,000); Supported Plus INR 119,999 / USD 1,200 (minimum INR 599,995 / USD 6,000). Prices: INR incl. 18% GST in India; US dollars excl. tax elsewhere (VAT, GST or sales tax added where applicable). Pay online by UPI, card or netbanking where a buy page exists; international cards work (charged in rupees); or request a US-dollar invoice by bank transfer. Buy / get a quote: https://zyvor.dev/buy. Custom pricing: contact sales@zyvor.dev.

## License

**Free, with no order** ([Kavira Free Use Addendum](FREE-USE-ADDENDUM.md)): evaluate on any number of nodes for 60 days (no production use), or run up to 3 nodes, production included. This applies where other text here says a paid order is needed.

Source-available under the **[Zyvor Production Licence v2.0](LICENSE)** (SPDX `LicenseRef-Zyvor-Production-2.0`; see [NOTICE](NOTICE)). Under the [Free Use Addendum](FREE-USE-ADDENDUM.md), evaluation is free for 60 days on any number of nodes (no production use), and use on up to 3 nodes for your own internal operations, production included, is free; beyond that a paid Order is needed. Copyright 2026 Zyvor AI Labs.

**Price:** INR 49,999 per team per year incl. 18% GST in India; US$504 per team per year excl. tax elsewhere. Buy: [zyvor.dev/buy](https://zyvor.dev/buy). Orders of USD 5,000 or more and quotes are invoiced in USD through Skydo.
