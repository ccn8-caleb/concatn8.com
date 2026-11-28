---
title: terraform-nexus
group: infrastructure
order: 2
status: Growing
summary: Terraform templates for AWS, Azure and GCP, drawn from infrastructure I've built at work and in my own projects.
repo: ccn8-caleb/terraform-nexus
preview:  # no app to show; the repository page is the front page
  url: https://github.com/ccn8-caleb/terraform-nexus
why: |
  A set of starting points for building with Terraform, based on work I've done in the
  past or am doing now.
stack: [Terraform, AWS, Azure, GCP]
roadmap:
  - title: Add modules that grow out of Kintsugi's cloud foundation
    status: next
---

The repository is organised by provider (`terraform-aws`, `terraform-az`,
`terraform-gcp`). As Kintsugi's Terraform layer takes shape, its reusable modules
will land here as standalone templates.
