---
title: Reibun
group: japanese
order: 11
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
  - title: Grammar catalog from N5 to N1
    when: 0.2.1
    status: done
    detail: About 490 JLPT grammar points, up from 85, plus about 50 connectives, each tagged with what it does in an argument.
  - title: Highlighter, connection threads and a chart of how a text's argument moves
    when: 0.2.2
    status: done
  - title: ★ word-order drill, with a question for every grammar point
    when: 0.2.3–0.2.6
    status: done
    detail: Built-in sentences for every level, plus about 2,800 from Tatoeba by native speakers.
  - title: Reading comprehension, where you also point to the sentence that proves your answer
    when: 0.2.5
    status: done
  - title: 0.3.0 Bookshelf (本棚)
    status: next
    detail: Import your own texts to analyse with Reibun's tools and generate drills from.
  - title: Flag ungrammatical or unnatural sentences while still analysing them
    status: later
---

- **Breakdown:** morphological analysis in the browser (kuromoji.js with the IPADIC
  dictionary, running in a Web Worker). The roughly 18 MB dictionary is fetched pinned
  and checksummed rather than committed.
- **Structure:** connection threads show which phrase each one attaches to, and a logic
  chart follows a longer text from cause to example to conclusion.
- **Grammar:** about 490 JLPT points from N5 to N1 matched against your sentence, with
  filters for level, group and logic function.
- **Reading:** mark up a passage and check your marks against Reibun's own analysis, then
  answer questions and tap the sentence that proves each answer.
- **Drills:** a ★ word-ordering drill covering every grammar point.

The dictionary build, linting and fetch tooling are written in Go.
