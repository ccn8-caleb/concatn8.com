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
| `static/shared/concatn8-apps.js` | The concatn8 app picker used by Avalon, Reibun, Kanji Nexus and Shaberi (see below) |

Unknown keys in content files fail the build, so typos don't disappear silently.
Project cards pull language and last-push date from the GitHub API for public repos
(`repo:`), cached in `.cache/github.json`.

**Deploy:** pushes to `master` build and deploy (`.github/workflows/pages.yml`), then
update the GitHub profile;
`development` and PRs run checks only. A weekly run refreshes the GitHub stats.

### The shared app picker

`static/shared/concatn8-apps.js` (served at `https://concatn8.com/shared/concatn8-apps.js`)
is the app menu behind the C+8 badge in Avalon, Reibun, Kanji Nexus and Shaberi. The
apps load it from here at runtime, so a change deployed to this site reaches all four
within about ten minutes (GitHub Pages caching), without releasing the apps. Each app
also bundles a copy, used until the hosted one loads and whenever it can't.

To change it: edit the file here, bump `C8_REVISION`, deploy. Bump `C8_PICKER_API` only
when the way apps call it changes (its options or returned handle); apps ignore a
hosted copy whose API differs from their own, so a breaking change only takes effect
as each app is released with it. Copy the file into the apps'
`site/js/core/concatn8-apps.js` at their next releases to refresh their fallback.

### The GitHub profile

The profile README at [github.com/ccn8-caleb](https://github.com/ccn8-caleb) (repository
`ccn8-caleb/ccn8-caleb`) is generated from this site's English content. It's a short
landing page, not a second portfolio: it sends visitors from GitHub to the site, and
visitors from the site to the repositories. It has:

- the banner: title, name and tagline
- the availability status
- buttons into the portfolio, the cloud page and LinkedIn
- the highlights
- each project group as a compact list, one chip per project, linking to its repository
  (or to its page here while the repository isn't public)

**It updates itself.** After each deployment from `master`, the `profile` job in
`.github/workflows/pages.yml` regenerates the profile from the content just deployed. If
anything changed, it pushes a commit to the profile's `main`. It pushes straight to `main`
instead of opening a pull request, because the content was already reviewed here, in this
repository's pull requests and release.

- **Access:** the job signs in with `PROFILE_DEPLOY_KEY`, a repository secret holding a
  deploy key that has write access to the profile repository and nothing else. To replace
  the key:
  1. Generate a new one: `ssh-keygen -t ed25519`.
  2. Add the public half to the profile repository's deploy keys, with write access.
  3. Store the private half as the secret here, then delete the old key.
- **Don't edit the profile by hand:** the next deployment overwrites `README.md` and
  `assets/*.svg`.

To see a change before it deploys, generate into a checkout of the profile repository:

```sh
go run . profile -out ../ccn8-caleb   # path to a checkout of ccn8-caleb/ccn8-caleb
```

The command writes `README.md` and `assets/*.svg`, and removes any other SVG in `assets/`,
which is the generator's own folder. It leaves every other file alone.

- **Why images:** GitHub shows a profile README without CSS or web fonts, so every styled
  part is an SVG in a light and a dark version, picked by `<picture>`.
- **Sizes:** GitHub's README column is 846px wide on a desktop and about 310–330px on a
  phone. Most images also come in a phone version (`*-narrow-*.svg`, drawn 330px wide), which
  `<picture>` picks on screens up to 767px wide. Only the buttons have one size for both.
- **Fixed GitHub themes:** for a signed-in viewer with a fixed light or dark theme, GitHub
  rewrites any `<source>` media containing `prefers-color-scheme: dark` (with the space) to
  match always or never. The phone sources spell it `(prefers-color-scheme:dark)` so they keep
  their width. The comment on `picture` in `internal/profile/profile.go` explains the trade-off.
- **Fonts:** text is drawn as outlines from the site's fonts. Static TTFs of Unbounded and
  Chivo live in `internal/profile/fonts/`, licensed like `static/fonts/OFL-*.txt`, and are
  read with `golang.org/x/image/font/sfnt`.
- **Colours:** the palette is copied from `static/css/site.css` into
  `internal/profile/svg.go`. Change both together.
- **Missing characters:** a character none of the fonts has fails the command instead of
  leaving a gap. The `→` is drawn as a shape.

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
  Japanese characters, or next to Japanese punctuation (、。・「」（）), don't become
  spaces. Any other line break does, including one before or after a link, bold or
  code (`internal/site/markdown.go`).
- In YAML, wrap Japanese text only inside `|` blocks. A wrapped plain value (no `|`)
  joins its lines with a space, which shows up as a gap in Japanese; the tests catch it.
- Japanese pages load IBM Plex Sans JP from `static/css/fonts-ja.css` (self-hosted
  Google Fonts slices in `static/fonts/ibm-plex-sans-jp/`; a page downloads only the
  slices for the characters it uses). English pages don't load it.

### Project screenshots (laptop + phone mockups)

Cards and project pages show each project's front page on a laptop and a phone. The
frames are CSS; the screens are WebP files in `static/img/projects/`, captured with a
small Go tool (its own module, so the site doesn't depend on chromedp):

    go -C tools/shots run . [-only reibun] [-chrome /path/to/chrome] [-no-sandbox]

It reads each project's `url`, or a `preview` block in the front matter:

    preview:
      url: https://example.com/      # what to capture (defaults to url)
      click: ["#button"]             # clicked in order before the capture
      ready: "#result:not([hidden])" # waited for before the capture
      skip: true                     # never capture (the card shows the name instead)
      css: "#badge { display: none }" # applied just before the capture
      login: /api/v1/auth/login      # POST $SHOTS_LOGIN (JSON) here first
      manual: true                   # only with -only (needs a local server)
      theme_key: app_theme           # localStorage key the app keeps "light"/"dark" in

Every screen is captured twice, light (`<slug>-desktop.webp`) and dark
(`<slug>-desktop-dark.webp`), and the mockups show the set that matches the site's
theme. Apps that follow the system setting need no `theme_key`; the tool emulates
`prefers-color-scheme` too.

Kintsugi has no public deployment, so its screens come from a local dev-mode portal
(the same setup as its Playwright tests). The capture blurs the host's container
names and hides the dev-mode 2FA badge:

    # in ../kintsugi/portal: KINTSUGI_DEV_MODE=true DEV_BYPASS_2FA=true PORT=9594 \
    #   PUBLIC_URL=http://localhost:9594 KINTSUGI_REPO_ROOT=.. \
    #   DATABASE_URL=postgres://…/kintsugi_e2e go run ./cmd/server
    SHOTS_LOGIN='{"email":"admin@kintsugi.local","password":"kintsugi-dev","totp":"000000"}' \
      go -C tools/shots run . -only kintsugi

Re-run it after a project's front page changes, then commit the new images.

Projects that aren't apps show a `brand` instead of a mockup (it takes precedence):

    brand:
      logo: /img/brands/infra-nexus-onlight.svg # full lockup; logo_dark for dark mode
      wide: true                                # a long, thin lockup: shown wider
      icon: /img/brands/<tool>.svg              # or a square icon with a label
      label: <Tool name>
      wordmark: true                            # or this site's conca+n8 mark
