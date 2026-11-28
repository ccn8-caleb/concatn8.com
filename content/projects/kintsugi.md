---
title: Kintsugi
group: infrastructure
order: 1
featured: true
status: In development
summary: An operator portal and platform blueprint that brings mixed infrastructure stacks into one control tower, written in Go.
repo_note: The repository opens to the public soon.
preview:  # no public deployment yet: a local dev-mode portal (see README, "Project screenshots")
  url: http://localhost:9594/
  login: /api/v1/auth/login
  manual: true
  theme_key: kintsugi_theme
  # Hide the dev-mode 2FA badge; blur the host's container names (personal services).
  css: "#twofa-status-badge { display: none !important } .container-icon-name { filter: blur(3px) }"
why: |
  It's the app I wish I'd had at my last job: a clear-cut control tower where you can
  centralize mixed infrastructure stacks, get meaningful data out of them, and jump
  straight to the in-depth tooling when something needs doing.
stack: [Go, Astro, PostgreSQL, Docker, OpenBao, Prometheus, Grafana, Playwright, GitHub Actions, Terraform (planned), Flux (planned)]
roadmap:
  - title: Template builder writes into your repo through the VSCode bridge
    status: now
  - title: Open the repository to the public
    when: December 2026
    status: next
  - title: Cloud foundation in Terraform (accounts and IAM, networking, managed Kubernetes, databases)
    status: next
  - title: GitOps cluster state with Flux
    status: later
  - title: FinOps, including PR cost estimates and off-hours scaling
    status: later
  - title: Reference stack (SSO, Git hosting, chat, file storage, monitoring), grown from earlier self-hosting work
    status: later
---

The name comes from the Japanese art of repairing broken pottery with gold lacquer.
The mended piece is as strong as the original, if not stronger. The project's motto
is *"We learn from our former failures. Through perseverance, we rebuild boldly,
beautifully and with firmness."*

## What works today

| Part | What it does |
|---|---|
| **Operator portal** | Go API with an Astro UI built into a single binary. Sign-in with password plus authenticator, or SSO through Authentik or Microsoft 365. Invitation-only accounts with viewer, operator and admin roles, and an audit log. |
| **Policy scanning** | `kintsugi-audit`, a CLI that checks Kubernetes labels, Terraform tags and Docker labels against repository policy, locally or in CI, and fails on violations. |
| **Live infrastructure view** | Running containers with CPU, memory and health, plus summary cards backed by real metrics, including an estimated hosting cost. |
| **Template builder** | Drag-and-drop building blocks for Terraform, Kubernetes and GitHub Actions. Operators draft, admins publish, with a live preview and policy check. |
| **Monitoring and secrets** | Provisioned Grafana and Prometheus dashboards for the Docker host, and an OpenBao secret store for development (AWS SSM for real deployments). |

CI runs Go tests and Playwright browser tests on every change.

## Where it's going

Kintsugi separates the platform into four layers: a Terraform **cloud foundation**,
stack-wide **config and secrets**, **GitOps** release management, and
**observability and FinOps**. `Development` stays fast and cheap, while `Staging`
and `Production` get strict isolation, dedicated data tiers and automated rollback.
