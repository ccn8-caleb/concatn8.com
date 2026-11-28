---
title: Reibun
group: japanese
order: 11
featured: true
status: Live
summary: Break Japanese sentences into their parts, match grammar patterns, and drill them. A sister project to Kanji Nexus.
url: https://reibun.concatn8.com
repo: ccn8-caleb/reibun
preview:  # tools/shots: analyse the first example sentence so the screen isn't empty
  theme_key: reibun_theme
  click: ["#bd-examples [data-example]"]
  ready: "#bd-toolbar:not([hidden])"
why: |
  I wanted to see how Japanese sentences are built: to reveal the parts of a sentence
  and collect grammar constructions for analysis and morphological research. Like Kanji
  Nexus, it could become an archetype for morphological breakdowns of other languages.
stack: [JavaScript (ES modules), kuromoji.js, Web Workers, Go (tooling), GitHub Actions, GitHub Pages]
roadmap:
  - title: Grammar catalog covering every JLPT-rated pattern, N5 to N1
    status: now
  - title: Highlighter, word-by-word connection threads, reading comprehension and the ★ word-order drill
    status: next
  - title: 0.3.0 Bookshelf (本棚)
    status: next
    detail: Import your own texts to analyse with Reibun's tools and generate drills from.
  - title: Flag ungrammatical or unnatural sentences while still analysing them
    status: later
---

- **Breakdown:** morphological analysis in the browser (kuromoji.js with the IPADIC
  dictionary, running in a Web Worker). The roughly 18 MB dictionary is fetched pinned
  and checksummed rather than committed.
- **Grammar:** a growing catalog of JLPT patterns matched against your sentence.
- **Drills:** a ★ word-ordering drill covering every grammar point, plus reading
  questions.

The dictionary build, linting and fetch tooling are written in Go.
