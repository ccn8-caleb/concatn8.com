---
title: Shaberi
group: japanese
order: 12
status: Live
summary: Shadow everyday Japanese phrases and get scored on words, pitch accent and rhythm, with arcade mini-games to keep you speaking.
url: https://shaberi.concatn8.com
repo: ccn8-caleb/shaberi
preview:
  theme_key: shaberi_theme
why: |
  Natural speaking practice is hard to get. We worry about making mistakes and
  embarrassing ourselves. Shaberi makes speaking Japanese more approachable, and the
  plan is a ton of mini-games that make climbing the spoken-Japanese ladder easier for
  people who are struggling.
stack: [JavaScript, Web Audio, YIN pitch tracking, Whisper (on-device, transformers.js), PWA, GitHub Actions, GitHub Pages]
roadmap_page: false  # shown on this project's page only
roadmap:
  - title: Many more mini-games for spoken practice
    status: now
---

Shaberi plays a short everyday phrase, listens while you say it back, and scores you:

| Part | How | Weight |
|---|---|---|
| Words | Speech recognition, or an optional on-device Whisper model that scores how close you were to the expected phrase | 40% |
| Pitch accent | Pitch tracked on the device (YIN) and checked against the Tokyo accent pattern, mora by mora | 35% |
| Rhythm | Your timing against the model, with a penalty for pauses | 25% |

Pitch and rhythm analysis never leave the device. The arcade has **瞬間しゃべり
Flash Speak** (few-second microgames) and **相づちグルーヴ Aizuchi Groove** (answer on
the beat while a friend tells a story).
