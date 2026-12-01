# mksrv

Go CLI and engine for declaring and operating self-hosted service stacks.

- Before calling a change done, run `make check` (lint, tests, schema lint and public-repository hygiene). `make help` lists the targets.
- This repository is public. Never commit deployment workspaces, Terraform state, secrets, real hostnames, email addresses, account IDs or routable IPs; examples stay synthetic. See "Public-repository safety" in `CONTRIBUTING.md`.
- Record non-obvious architecture decisions in `docs/explanation/decisions/`. An accepted ADR is never rewritten: write a new one that supersedes it.
- Go conventions are in `CONTRIBUTING.md`.
- Machine-specific instructions go in `AGENTS.local.md` (git-ignored); read it if it exists.
