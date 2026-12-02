---
title: Terraform Nexus
group: infrastructure
order: 3
status: Growing
summary: Terraform templates for AWS, Azure and GCP, drawn from infrastructure I've built at work and in my own projects.
repo: ccn8-caleb/terraform-nexus
brand:  # a template collection, not an app: show the tool it builds with
  logo: /img/brands/terraform-onlight.png
  logo_dark: /img/brands/terraform-ondark.png
  alt: Terraform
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
