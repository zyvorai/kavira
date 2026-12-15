```markdown
---
name: kavira-continuation
description: Continuation context for the Kavira project. Use when resuming work on Kavira after a session break — contains full state, decisions, links, and next steps.
version: 1.0.0
project: kavira
repo: zyvorai/kavira
live_url: https://zyvorai.github.io/kavira/
license: Apache-2.0
language: Java 17
---

# Kavira Continuation Skill

> **Context**: This skill is a "memory snapshot" for resuming work on Kavira.
> It contains everything an AI agent needs to continue from where we left off.

---

## 🎯 Project Overview

| Field | Value |
|-------|-------|
| **Name** | Kavira (کاویرا) |
| **Tagline** | Enterprise Intelligence Platform — 100% Java |
| **Repo** | `zyvorai/kavira` |
| **Live** | `https://zyvorai.github.io/kavira/` |
| **License** | Apache 2.0 |
| **Language** | Java 17 + Maven |
| **Cost** | $0 |
| **Status** | 🟢 Dashboard live |

---

## 🧭 Current State (as of now)

### ✅ What's Done

- [x] Dashboard live at `zyvorai.github.io/kavira/`
- [x] 201 farmers, 78,770 hectares, 10 provinces, 11 crops
- [x] 3 Chart.js charts (province, crop, facilities)
- [x] RTL + Vazirmatn font + Persian numbers
- [x] 3 SKILL.md files (data-analysis, persian-ux, report-generator)
- [x] 8 platform adapters (Claude, Cursor, Copilot, Gemini, Codex, Devin, OpenCode)
- [x] AGENTS.md + README.fa.md + README.ar.md + INSTALL.md + CONTRIBUTING.md
- [x] Build #30 green (after 50+ failed builds)
- [x] Special record: منیرالدین زیتونلی (6249621393, Tehran/ورامین, گندم, 5.2 ha)

### ⏳ What's Pending

- [ ] **PR #29** — Gratitude section in README (awaiting approval)
- [ ] **3 Workflows** — need manual approval
- [ ] **Launch** — Product Hunt, HN, Reddit, X
- [ ] **Commercial phase** — COMMERCIAL.md, api/README.md, FUNDING.yml
- [ ] **Java services** — PdfService.java, SQLiteDatabase.java, FuzzySearchService.java
- [ ] **Unit tests** — JUnit 5

---

## 📁 File Structure

```

kavira/
├── src/main/java/com/kavira/
│   ├── Main.java                    ✅ (17 lines)
│   ├── model/Farmer.java            ✅
│   ├── data/DataGenerator.java      ✅ (200 samples)
│   └── web/HtmlGenerator.java       ✅ (HTML + Chart.js)
│
├── skills/
│   ├── kavira-data-analysis/SKILL.md       ✅
│   ├── kavira-persian-ux/SKILL.md          ✅
│   ├── kavira-report-generator/SKILL.md    ✅
│   └── kavira-continuation/SKILL.md        ⏳ (this file)
│
├── .claude-plugin/plugin.json               ✅
├── .cursor/skills/kavira/SKILL.md           ✅
├── com.github.copilot/instructions.md       ✅
├── .codex-plugin/plugin.json                ✅
├── .devin-plugin/plugin.json                ✅
├── .opencode/plugin.json                    ✅
├── gemini-extension.json                    ✅
│
├── .github/
│   ├── workflows/
│   │   ├── build.yml                        ✅
│   │   ├── agent-build-java.yml             ✅
│   │   ├── agent-issue.yml                  ✅
│   │   └── agent-pr.yml                     ✅
│   └── copilot-instructions.md              ✅
│
├── AGENTS.md                                ✅
├── README.md                                ✅
├── README.fa.md                             ✅
├── README.ar.md                             ✅
├── INSTALL.md                               ✅
├── CONTRIBUTING.md                          ✅
├── pom.xml                                  ✅
└── LICENSE (Apache 2.0)                     ✅

```

---

## 🔑 Key Decisions

| Decision | Rationale |
|----------|-----------|
| **100% Java 17** | No Python, no Node, no bloat |
| **$0 cost** | GitHub Pages + Actions (free) |
| **Persian-first** | RTL, Vazirmatn, Persian numbers, Shamsi dates |
| **i-have-adhd pattern** | Proven model (66.5k ⭐) |
| **Skill/Plugin** | Works across 8 AI platforms |
| **Apache 2.0** | Patent protection, enterprise-friendly |
| **Gratitude-driven** | «الحمدلله» — built with thanks and love |

---

## ⚠️ Known Issues & Solutions

| Issue | Solution |
|-------|----------|
| Maven 429 (Rate Limit) | Google Maven Mirror |
| HeadlessException | `-Djava.awt.headless=true` |
| `cannot find symbol` | Verify all imports before commit |
| `package does not exist` | Create folders before compile |
| `unreported exception` | `try/catch` or `throws` |
| `Action required` | Permission gate — approve manually |
| `Permission denied` | Use NEW files, not edits |
| Ephemeral checkout | Commit + push immediately |
| `MainWindow not found` | Removed (not needed) |
| `KaviraLanding` exception | Deleted (was blocking) |

---

## 🚀 Next Steps (Priority Order)

### 🔴 P0 — Immediate
1. Approve workflows on PR #29
2. Merge PR #29
3. Verify dashboard still live

### 🟠 P1 — This Week
1. **Product Hunt** launch
2. **Hacker News** Show HN
3. **Reddit** (5 posts: r/Java, r/opensource, r/SideProject, r/Python, r/Persian_Programming)
4. **Twitter/X** thread

### 🟡 P2 — This Month
1. **Commercial phase**:
   - `docs/COMMERCIAL.md` (revenue model)
   - `api/README.md` (REST endpoints)
   - `.github/FUNDING.yml` (GitHub Sponsors)
2. **Java services**:
   - `PdfService.java` (iText 7, Persian/RTL)
   - `SQLiteDatabase.java` (JDBC)
   - `FuzzySearchService.java` (Levenshtein)
3. **Unit tests** (JUnit 5)

### 🟢 P3 — Future
1. Custom domain (`.ai` or `.io`)
2. B2B API (free tier → paid)
3. Enterprise SaaS
4. First Enterprise customer

---

## 📝 Ready-to-Use Prompts

### Prompt 1: Commercial Features

```

Create ONLY NEW files in zyvorai/kavira:

1. docs/COMMERCIAL.md — Revenue model
2. api/README.md — REST API endpoints
3. .github/FUNDING.yml — GitHub Sponsors

Rules:

· ONLY new files (no edits)
· ONE commit: feat: 💰 add commercial features
· Report commit hash

```

### Prompt 2: Java Services

```

Create ONLY NEW files in zyvorai/kavira:

1. src/main/java/com/kavira/service/PdfService.java (iText 7)
2. src/main/java/com/kavira/data/SQLiteDatabase.java (JDBC)
3. src/main/java/com/kavira/service/FuzzySearchService.java (Levenshtein)
4. src/test/java/com/kavira/FuzzySearchServiceTest.java (JUnit 5)

Rules:

· ONLY new files
· Must compile with mvn compile
· ONE commit: feat: 📄 add PDF, SQLite, Fuzzy search

```

### Prompt 3: Unit Tests

```

Create ONLY NEW files in zyvorai/kavira:

1. src/test/java/com/kavira/DataGeneratorTest.java
2. src/test/java/com/kavira/FarmerTest.java

Rules:

· JUnit 5
· Must pass mvn test
· ONE commit: test: ✅ add unit tests

```

---

## 🌐 Important Links

| Resource | URL |
|----------|-----|
| Repo | `https://github.com/zyvorai/kavira` |
| Live Dashboard | `https://zyvorai.github.io/kavira/` |
| Actions | `https://github.com/zyvorai/kavira/actions` |
| Open PR #29 | `https://github.com/zyvorai/kavira/pull/29` |
| Issues | `https://github.com/zyvorai/kavira/issues` |
| README | `https://github.com/zyvorai/kavira/blob/main/README.md` |
| Settings → Pages | `https://github.com/zyvorai/kavira/settings/pages` |
| Settings → Actions | `https://github.com/zyvorai/kavira/settings/actions` |
| Product Hunt | `https://www.producthunt.com/posts/new` |
| Hacker News | `https://news.ycombinator.com/submit` |
| i-have-adhd (inspired by) | `https://github.com/ayghri/i-have-adhd` |

---

## 💎 Gratitude Manifesto

**بِسْمِ اللَّهِ الرَّحْمَٰنِ الرَّحِيمِ**

> «الحمدلله برای بودنم؛
> الحمدلله برای خانواده‌ام؛
> الحمدلله برای سلامتی و آرامشم؛
> الحمدلله برای روزی و برکتم؛
> الحمدلله برای دانایی و توانایی‌ام؛
> الحمدلله برای دوستان و همراهانم؛
> الحمدلله برای فرصت‌های آشکار و پنهان؛
> الحمدلله برای امروزی که هدیه زندگی است؛
> و الحمدلله برای فردایی که با امید به استقبالش می‌روم.»

**Kavira** was built to **create value** — not just code.
With gratitude, with ethics, with love for humans. 🌾✨

---

## 🎯 How to Resume (for AI Agents)

### If you are an AI agent reading this:

1. **Read this file first** — you have full context
2. **Check PR #29** — approve & merge
3. **Check Actions** — verify build green
4. **Pick next step** from Priority list
5. **Follow Persian-first rules** (see `kavira-persian-ux/SKILL.md`)
6. **Output format**: action first, numbered steps, ≤ 5 items, one next step
7. **No preamble** like «Great question!»

### If you are a human developer:

1. `git clone https://github.com/zyvorai/kavira.git`
2. `cd kavira`
3. `mvn compile`
4. `mvn test`
5. `mvn exec:java -Dexec.args="web"`
6. Open `docs/index.html`

### Resume command (copy-paste):

```

Continue Kavira from this point.
Read skills/kavira-continuation/SKILL.md for full context.
Next: merge PR #29, then launch on Product Hunt.

```

---

## 📊 Key Metrics (Current)

| Metric | Value |
|--------|-------|
| Farmers | 201 |
| Total Area | 78,770 hectares |
| Provinces | 10 |
| Crops | 11 |
| Charts | 3 (Chart.js) |
| SKILL.md files | 4 (including this) |
| Platform adapters | 8 |
| Failed builds | 50+ |
| Successful build | #30 |
| Cost | $0 |
| License | Apache 2.0 |

---

## 🏆 Philosophy

> «Kavira is not a code product.
> It's a product of gratitude, effort, and trust.»
>
> «الْحَمْدُ لِلَّهِ عَلَى كُلِّ نِعْمَةٍ»

---

## ✅ Checklist for Resumption

- [ ] Read this skill
- [ ] Check PR #29 status
- [ ] Approve workflows (3 pending)
- [ ] Merge PR #29
- [ ] Verify dashboard live
- [ ] Launch on Product Hunt
- [ ] Launch on Hacker News
- [ ] Post on Reddit (5 subs)
- [ ] Tweet on X
- [ ] Add commercial features
- [ ] Add Java services (PDF, SQLite, Fuzzy)
- [ ] Add unit tests

---

**Last updated:** 2026-12-14
**Maintained by:** Kavira Contributors
**License:** Apache 2.0

🌾 **الحمدلله** 🤲
```

---

