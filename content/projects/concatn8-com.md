---
title: concatn8.com
group: infrastructure
order: 5
status: Live
summary: This site, built by a small static site generator in Go and deployed to GitHub Pages by GitHub Actions.
repo: ccn8-caleb/concatn8.com
brand:  # you are looking at it, so show the mark instead of a screenshot of itself
  wordmark: true
why: |
  I wanted a portfolio that shows the work instead of describing it. That includes how
  the site itself is built and shipped.
stack: [Go, html/template, goldmark, GitHub Actions, GitHub Pages, Cloudflare]
---

- **Content is data.** Projects, certifications and roadmaps live in YAML and Markdown
  files. Unknown fields fail the build, so a typo can't vanish silently.
- **English and Japanese.** The Japanese site is built from the same content at
  `/ja/`. Anything untranslated falls back to English, and a missing interface string
  fails the build.
- **Live stats.** At build time, the generator pulls each public repository's language
  and last-push date from the GitHub API. It falls back to a cache, so the build never
  depends on the network.
- **Checked on every push.** `gofmt`, `go vet` and the tests run first. The tests build
  the whole site and check that every internal link resolves.
- **No JavaScript framework.** One stylesheet and a few lines of script for the theme
  and language switches.
