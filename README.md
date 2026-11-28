# concatn8.com

A portfolio and place to represent my projects, my abilities, what I want to do with my work and what I would like to continue working on in the future.

Right now, with AI there are many opportunities to create and build things which would have taken much more time, much more energy, things which we don't always have in life. I also want to share about my experience working with AI and building things I genuinely believe hope will help many people.

My digital resume should also be hosted on this site, without revealing details that would undermine my privacy completely.

---

## Working on the site

A small static site generator in Go. Content is YAML and Markdown; output is plain HTML
deployed to GitHub Pages.

```sh
go run . serve           # http://localhost:8080, drafts shown, reloads on save
go run . build           # production build into ./dist (drafts left out)
go test ./...            # builds the whole site and checks every internal link
```

Set `GITHUB_TOKEN` (or `GH_TOKEN`) to avoid API rate limits; `-offline` uses the cache only.

| Edit this | To change |
|---|---|
| `content/site.yaml` | Name, tagline, intro, home-page highlights, "Right now", project groups, links |
| `content/cloud.yaml` | Certifications, professional experience, skills |
| `content/roadmap.yaml` | Goals and personal learning roadmap |
| `content/projects/*.md` | One file per project: front matter (summary, why, stack, roadmap) + case study |
| `content/notes/*.md` | Notes; `draft: true` keeps them out of production |
| `content/pages/*.md` | Free-form pages at `/<file name>/`; `nav: true` adds them to the header |
| `templates/`, `static/` | Layout, styles, theme switch |
| `diagrams/` | draw.io starting points for architecture diagrams |

Unknown keys in content files fail the build, so typos don't disappear silently.
Project cards pull language and last-push date from the GitHub API for public repos
(`repo:`), cached in `.cache/github.json`.

**Deploy:** pushes to `master` build and deploy (`.github/workflows/pages.yml`);
`development` and PRs run checks only. A weekly run refreshes the GitHub stats.

### Translating (日本語)

English is the source and lives at `/`. Japanese is built from the same content at
`/ja/`, and the EN | 日本語 switch in the header links between the two copies of
each page (a click is remembered; a browser set to Japanese starts in Japanese).

- Translate a YAML file by adding `<name>.ja.yaml` next to it (`site.ja.yaml`,
  `cloud.ja.yaml`, `roadmap.ja.yaml`). It is decoded on top of the English file:
  fields you leave out stay English, and lists are replaced whole.
- Translate a project, note or page by adding `<slug>.ja.md` next to `<slug>.md`.
  Its front matter only needs the fields you translate; an empty body keeps the
  English body.
- Anything untranslated is shown in English on the Japanese page, tagged `lang="en"`
  (and project/note/page bodies get a small "このページは英語のみです" note).
- Interface strings (menus, buttons, headings in templates) are in
  `internal/site/i18n.go`. A missing Japanese string fails the build.
- Japanese paragraphs can be wrapped freely in the source; line breaks between
  Japanese characters don't become spaces.
- In YAML, wrap Japanese text only inside `|` blocks. A wrapped plain value (no `|`)
  joins its lines with a space, which shows up as a gap in Japanese; the tests catch it.
- Japanese pages load IBM Plex Sans JP from `static/css/fonts-ja.css` (self-hosted
  Google Fonts slices in `static/fonts/ibm-plex-sans-jp/`; a page downloads only the
  slices for the characters it uses). English pages don't load it.
