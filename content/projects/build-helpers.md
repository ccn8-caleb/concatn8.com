---
title: build-helpers
group: infrastructure
order: 2
featured: true
summary: "`bh`, one Go binary of CI/CD helpers: Terraform plan gates, registry logins and image pushes, and container releases to Amazon ECS, Azure Container Apps and Kubernetes from GitLab CI or GitHub Actions."
url: https://build-docs.concatn8.com
repo: ccn8-caleb/build-helpers
brand:  # a command-line tool: show its docs site's powerline header instead of a screenshot
  logo: /img/brands/build-helpers-onlight.svg
  logo_dark: /img/brands/build-helpers-ondark.svg
  alt: build-helpers (bh)
  wide: true
why: |
  Pipelines tend to collect fragile shell snippets that every project copies and nobody
  tests. The build tooling I worked on at a previous employer informed this latest
  iteration: I've revisited and revised that build work in Go, in the open, as tested
  code with clear output and consistent exit codes, for whichever CI system a team
  happens to use.
stack: [Go, Cobra, Docker, Amazon ECR, Amazon ECS, Azure Container Registry, Azure Container Apps, Kubernetes, Terraform, GitLab CI, GitHub Actions]
roadmap:
  - title: bh release on Amazon ECS and Azure Container Apps
    when: 0.1.4–0.1.5
    status: done
  - title: Kubernetes deploys on AKS, EKS or any kubeconfig context
    when: 0.1.6
    status: done
  - title: Reference environments in Terraform and end-to-end tests against real clouds
    when: 0.1.7
    status: done
    detail: Short-lived AWS and Azure environments with every release target, built and torn down by the tests, with credentials issued per run through OIDC or OpenBao.
  - title: Every release target passing on real clouds, with Container Apps failures that explain themselves
    when: 0.1.8
    status: done
    detail: The first Azure runs found three bugs in how Container Apps failures were reported. Fixed, and verified on Azure before release.
  - title: Every command tested end to end against fake cloud CLIs, with an 85% coverage floor in CI
    when: 0.1.10
    status: done
  - title: Catch a bad image on Container Apps within a minute, not ten
    when: 0.1.17
    status: done
    detail: bh now reads the replicas' state, so a missing image or a crashing container fails the deploy in about a minute. Verified on Azure.
  - title: "`bh run -- <command>`: run any tool's command unchanged, timed, across directories, with a JSON report"
    when: 0.1.18
    status: done
    detail: The tool's own flags, with nothing new to learn. bh only adds what goes around the command.
  - title: Reports that steps and jobs share, summarised as a table for the GitHub job summary
    when: 0.1.19
    status: done
  - title: "0.2.0: every CI step wrapped, reported and checked, with custom resources validated against their CRDs"
    when: 0.2.0
    status: done
    detail: bh is now the wrapper every CI step runs through, not just a set of deploy helpers. Kintsugi's Pipelines page and infra-nexus' CI read its reports.
  - title: Ready-made pipeline templates (a GitHub composite action and a GitLab CI component)
    status: later
---

`bh` groups its helpers by the tool they work with, and every command shares the same
`--help` text, shell completion and exit codes (`0` passed, `1` found a problem,
`2` bad usage). Documentation, including a command reference generated from the code,
is at [build-docs.concatn8.com](https://build-docs.concatn8.com).

| Group | What it's for |
| --- | --- |
| `bh run` / `bh report` | Run any command unchanged, timed and recorded as a JSON report; summarise a job's steps as a table |
| `bh terraform` | Formatting and validation checks, plan summaries for pull requests, a "no destroys" gate |
| `bh github` | Step outputs, job summaries and pull request comments that update in place |
| `bh kubernetes` | Deploys and scaling, waiting on rollouts in parallel, AKS and EKS credentials, flagging `:latest` and unpinned images, validating manifests and custom resources |
| `bh docker` | Registry login on AWS, Azure, Google Cloud or anywhere else; tags every job agrees on; pushes |
| `bh ecs` / `bh aca` | Deploy an image to an ECS service or a Container App, wait for it, and show why it failed |
| `bh release` | A whole container release (push, deploy, clean up) configured once through pipeline variables |
| `bh static` | Versioned asset URLs and a service worker precache for static PWAs |

**One release, any pipeline.** `bh release` carries over what I learned building
release tooling at a previous employer, revised in Go. Pipeline variables are the
interface: set the registry, the image and the service, and `bh` works out the cloud
and the target from them. It reads branch, commit and
pipeline number from GitLab CI or GitHub Actions alike, and a canary mode deploys to a
pre-environment and scales it back down if the release fails.

**Failures that explain themselves.** A deploy doesn't just time out. When ECS tasks
stop, `bh ecs deploy` prints why; when a Container App can't start, `bh aca` fails
within about a minute and prints its system logs; when a pod can't pull its image or keeps
crashing, `bh kubernetes deploy` fails at once with the container's last log lines.

**Tested against real clouds.** End-to-end tests build short-lived environments in
Terraform, run five release scenarios (a good canary, a good deploy, a missing image, a
crashing container and the cleanup) and always tear everything down. `bh release`
passes them on Amazon ECS, Amazon EKS, Azure Kubernetes Service and Azure Container
Apps. The first Azure runs found real bugs, which were fixed and verified on Azure
before the release went out.

**Released in small steps.** Each feature ships as its own patch release with a
changelog entry (a test fails the build without one), and design decisions are recorded
in the repository alongside the code.
