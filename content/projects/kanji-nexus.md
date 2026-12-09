---
title: Kanji Nexus
group: japanese
order: 10
featured: true
status: Live
summary: Map the kanji shared across your vocabulary as a connected graph, then drill it with spaced repetition. Runs in the browser and imports Anki decks.
url: https://kanjinexus.concatn8.com
repo: ccn8-caleb/kanji-nexus
preview:
  theme_key: kanji_nexus_theme
why: |
  I wanted to see which kanji are shared by the vocabulary I come across in daily life.
  Over time it became clear that its real form is an open-source data tool for
  collections of Japanese words, and it could serve as an archetype for other languages
  too.
stack: [JavaScript (ES modules), d3-force, sql.js, PWA, GitHub Actions, GitHub Pages, Cloudflare]
roadmap:
  - title: Open-source data tool for collections of Japanese words
    status: now
  - title: "0.8.0: a daily study plan for the SRS drill"
    status: now
    detail: Daily limits for new cards and reviews, a drill home page with a forecast, decks built from saved filters, and cards for the components kanji share.
  - title: Archetype for other languages
    status: later
---

- **Map:** an interactive graph of kanji and the words that use them, with typed links,
  auto-arrange, and undo/redo.
- **Stats and index:** the top kanji "hubs" in your vocabulary, plus a searchable
  gojūon index.
- **SRS drill:** SM-2 flashcards, from kanji to reading or the reverse, with homophones
  masked.
- **Anki import:** `.apkg`/`.colpkg`, including the newer zstd format, or CSV. Example
  sentences and review progress come along, and files never leave the device.

There are no accounts and no server: it's all static files.

## How it's built

I lead the project end to end: product direction, specifications, architecture
decisions and code review. Most of the implementation is written by AI coding
assistants (Claude and Gemini) working from those specs, and I review and test every
change before it ships. Releases follow a branch flow
(feature → `development` → `master`), CI checks lint, formatting and the changelog,
and every version is recorded.
