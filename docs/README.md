# Docs

| File | What |
| --- | --- |
| `design/UX-CONTRACT.md` | Console design rules, tokens, laws, checklist |
| `CLASSES.md` | The eight incident classes: models, bounds, determinism, rejected ideas |
| `ANALYSIS.md` | repeat, minimize, postmortem, export |
| `RESEARCH.md` | Prior art, ranked ideas, what was built and rejected |
| `proposals/0001-kavira-incident-compiler.md` | Original proposal |
| `social/` | Hero (`kavira-hero-dark`), share card, and their HTML sources |
| `ux/` | Console screenshots, README cards, demo GIF |

## Regenerating assets

Everything in `social/` and `ux/` that is an image is generated. The HTML and scripts are the source of truth.

```bash
make shots                       # docs/ux/*.png: every page, light, dark, 390px (needs playwright-core)
make demo                        # docs/ux/kavira-demo.gif (needs playwright-core and ffmpeg)
./docs/social/build.sh           # hero, share card, apple-touch-icon (macOS: Chrome + sips)
./docs/ux/build-readme-cards.sh  # README cards
```

`scripts/e2e.cjs` and `scripts/demo.cjs` find Playwright through a local install or `KAVIRA_PW_PATH=<dir containing playwright-core>`.

GitHub's **social preview** is uploaded by hand: Settings → General → Social preview → `docs/social/kavira-hero-dark.jpg`. The `og:image` the console and the site serve points at the Pages copy of the same file.
---

## 💎 Gratitude / شکرگزاری

**بِسْمِ اللَّهِ الرَّحْمَٰنِ الرَّحِيمِ**

> «الحمدلله برای بودنم؛  
> الحمدلله برای خانواده‌ام؛  
> الحمدلله برای سلامتی و آرامشم؛  
> الحمدلله برای روزی و برکتم؛  
> الحمدلله برای دانایی و توانایی‌ام؛  
> الحمدلله برای فرصت‌های آشکار و پنهان؛  
> الحمدلله برای امروزی که هدیه زندگی است؛  
> و الحمدلله برای فردایی که با امید به استقبالش می‌روم.»

**Kavira** ساخته شد تا **ارزش** خلق کند — نه فقط کد.  
با شکرگزاری، با اخلاق، با عشق به انسان‌ها. 🌾✨

---

**الْحَمْدُ لِلَّهِ عَلَى كُلِّ نِعْمَةٍ**
