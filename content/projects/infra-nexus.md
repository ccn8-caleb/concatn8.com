---
title: infra-nexus
group: infrastructure
order: 3
featured: true
status: Growing
summary: Reference infrastructure, tested in CI. Terraform modules for AWS, the AWS and Azure environments built from them, and the Kubernetes layer that runs on those clusters.
repo: ccn8-caleb/infra-nexus
brand:  # reference infrastructure, not an app: show the tools it builds with
  logo: /img/brands/infra-nexus-onlight.svg
  logo_dark: /img/brands/infra-nexus-ondark.svg
  alt: Terraform and Kubernetes
  wide: true
why: |
  I wanted one public place where a reviewer can follow the whole path from network to
  cluster to workload, with every piece tested. It replaces my older Terraform and
  CloudFormation template collections. Only infrastructure lives here. The deploy and
  release mechanics live in build-helpers, which applies these environments to real
  clouds in its end-to-end tests.
stack: [Terraform, AWS, Azure, Kubernetes, Flux, kind, GitHub Actions]
roadmap:
  - title: Modules for an AWS network, ECS Fargate, EKS and a GitHub OIDC role
    when: 0.1.0
    status: done
  - title: The AWS and Azure environments behind build-helpers' end-to-end tests
    when: 0.1.0
    status: done
    detail: ECS, EKS, Container Apps and AKS, plus the one-time GitHub OIDC identities, so CI holds no cloud keys.
  - title: Versioned releases, with tests enforced in every Terraform directory
    when: 0.1.0
    status: done
  - title: Kustomize overlays for kind, EKS and AKS
    when: 0.1.1
    status: done
    detail: On EKS and AKS, three replicas spread across availability zones.
  - title: GitOps with Flux, reconciling each cluster's overlay
    when: 0.1.2
    status: done
    detail: EKS and AKS follow the release tags, with no credentials. In CI, kind follows the commit under test.
  - title: Step-by-step reports from CI, with durations and a summary for every job, through build-helpers
    status: now
  - title: The platform as modules each cluster picks from (Gateway API with Envoy Gateway, cert-manager, external-secrets on workload identity, OpenBao, Prometheus and Grafana)
    status: now
    detail: Each module is reconciled by its own Flux Kustomization once the modules it needs are ready, so one that fails holds up only what needs it. Each is tested on its own on kind in CI.
  - title: Flux reporting each release it applies back to GitHub, as a commit status
    status: later
  - title: Admission policy
    status: later
---

- **Modules:** reusable Terraform for AWS. There's a VPC with public subnets and no NAT
  gateway, an ECS Fargate cluster whose services a deploy tool updates, an EKS cluster
  with access entries, and an IAM role that GitHub Actions assumes without stored keys.
  Each module's README reference is generated from its code, so the two can't drift
  apart.
- **Environments:** complete root configurations built from those modules. The first
  one is the set of AWS and Azure targets (ECS, EKS, Container Apps, AKS) that the
  end-to-end tests of [build-helpers](/projects/build-helpers/) deploy to.
- **Kubernetes:** a reference workload under the restricted Pod Security standard. It
  runs as non-root on a read-only filesystem, with its image pinned by digest, probes, a
  PodDisruptionBudget and zero-downtime rollouts. Each cluster (kind, EKS, AKS) has
  its own overlay, which Flux keeps in sync with the latest release. CI applies every
  overlay to a throwaway kind cluster on every push and smoke-tests it through its
  Service, then has Flux roll it out from the commit and tests it again.

**Tests:** 28 plan-only `terraform test` runs with mock providers cover all 8 Terraform
directories, and every input validation rule has a test that triggers it. CI fails when a
directory or rule loses its tests. Releases are tagged (`?ref=v0.1.2`), with a changelog
entry for every version.
