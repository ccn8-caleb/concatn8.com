# CLAUDE.md

Before building anything here, read and follow the AI build rules in the private
repository `ccn8-caleb/org-philosophy` (`ai-build-rules.md`). If this session can't
read that repository, say so before starting, so the owner can attach it.

How documentation is written, and when a decision needs a record, is in the same
repository (`docs/documentation.md`, `docs/decisions/`). Smaller decisions are
explained in the commit message.

## This repository

- How to run, build and test the site, and which file to edit for what:
  [README.md, "Working on the site"](README.md#working-on-the-site).
- Before calling a change done, run what CI runs:
  `gofmt -l .`, `go vet ./...`, `go test ./...`.
- Branch from `development`. Only `master` deploys, and only the owner merges to it.
