---
title: Kintsugi
group: infrastructure
order: 1
featured: true
status: Alpha
summary: An operator portal that brings mixed infrastructure stacks into one control tower, written in Go.
url: https://kintsugi-demo.concatn8.com
repo: ccn8-caleb/kintsugi
preview:  # the public demo: synthetic data, answered in the browser
  theme_key: kintsugi_theme
  css: ".demo-banner { display: none !important }"
why: |
  It's the app I wish I'd had at my last job: a clear-cut control tower where you can
  centralize mixed infrastructure stacks, get meaningful data out of them, and jump
  straight to the in-depth tooling when something needs doing.
stack: [Go, Astro, PostgreSQL, Docker, OpenBao, AWS SSM, Grafana, GitHub API, Playwright, GitHub Actions, build-helpers]
roadmap:
  - title: Public repository and a live demo on synthetic data
    when: 0.7.0
    status: done
  - title: Configs & secrets, compared across the repository, running containers and the secret store
    status: done
  - title: Pipelines, from build-helpers' step reports
    when: 0.7.0
    status: done
  - title: Repositories, pull requests and CI runs read from GitHub, with CI reports imported from Actions artifacts
    when: 0.7.2
    status: done
    detail: Read-only, with a sync interval you set, and conditional requests so a quiet repository costs almost nothing.
  - title: A redesigned Overview, with cards that open what's behind their number and a full-screen HUD
    when: 0.7.2
    status: done
  - title: A documentation site, rolled out with each release
    status: next
  - title: Template builder writes into your repo through the VSCode bridge
    status: next
  - title: Several secret stores, with rotation through the store and a second approver
    status: next
  - title: Clusters page on live data instead of samples
    status: later
  - title: Cost estimates on pull requests
    status: later
---

The name comes from the Japanese art of repairing broken pottery with gold lacquer.
The mended piece is as strong as the original, if not stronger. The project's motto
is *"We learn from our former failures. Through perseverance, we rebuild boldly,
beautifully and with firmness."*

## What works today

Try it in the browser: the [public demo](https://kintsugi-demo.concatn8.com) runs the
real portal's UI on synthetic data, with a role switcher to see what a viewer, an operator
and an admin can do.

| Part | What it does |
|---|---|
| **Operator portal** | Go API with an Astro UI built into a single binary. Sign-in with password plus authenticator, or SSO through Microsoft 365 or Authentik. Invitation-only accounts with viewer, operator and admin roles, and an audit log of every change. |
| **Policy scanning** | `kintsugi-audit`, a CLI that checks Kubernetes labels, Terraform tags and Docker labels against repository policy, locally or in CI, and fails on violations. |
| **Live infrastructure view** | Running containers with CPU, memory, health and networks, plus summary cards backed by real metrics, including an estimated hosting cost. Click a card to see what's behind its number, or put them all on a wall display with HUD mode, which lists what changes. |
| **Pipelines** | Every CI step run through [build-helpers](/projects/build-helpers/)' `bh run`, with each step's outcome and duration, and which steps are slowest and fail most. |
| **Repositories** | Open pull requests with their review and CI state, branches, and commits waiting for a release, synced read-only from GitHub. |
| **Configs and secrets** | What the repository declares, what running containers use and what the secret store (OpenBao, Vault or AWS SSM) holds, side by side. It reads metadata only: secret values never reach the portal. |
| **Template builder** | Drag-and-drop building blocks for Terraform, Kubernetes and GitHub Actions. Operators draft, admins publish, with a live preview and policy check. |
| **VSCode bridge** | Opens repository files and runs CLI commands in VSCode from the portal, each command after you confirm it. |

CI runs Go tests against a real PostgreSQL, UI unit tests, and Playwright browser
tests against both the portal and the demo on every change.
