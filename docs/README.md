# Peek docs index

Open only the rows that match your task. Site pages under `src/content/docs/` are the published website's content.

## Architecture

- [Architecture overview](architecture/overview.md) - how the Go codebase is organized and why; read when changing package boundaries or adding a component.
- [Generated architecture model](architecture.md) - SysML-derived part and dependency summary, generated from `sysml/model/`; read when checking the modelled structure, never edit by hand.

## Guides

- [Internal operations](guides/operations.md) - the operator checklist: topology, backups, upgrades, backends, email and observability; read when deploying or running a server.

## Reference

- [Security and coverage audit 2026-10](reference/2026-10-security-and-coverage-audit.md) - findings and fixes from the October 2026 audit; read when reviewing security history or test coverage gaps.

## Website pages

- [Peek documentation home](src/content/docs/index.md) - landing page of the docs site; read when changing site navigation or intro text.
- [User manual](src/content/docs/manual.md) - compact task manual for users, admins and operators; read when documenting a task-level workflow.
- [Using Peek](src/content/docs/using-peek.md) - uploading, sharing, comments and activity; read when changing user-facing upload or review behaviour.
- [Server setup](src/content/docs/server-setup.md) - install, first-run setup and production URL; read when changing install or first-run behaviour.
- [Auth and access](src/content/docs/auth-access.md) - local login, OAuth, invites, tokens and visibility; read when changing authentication or access rules.
- [Storage, limits and retention](src/content/docs/storage-retention.md) - file or S3 storage, upload limits and backups; read when changing storage or retention.
- [Deployment platforms](src/content/docs/deployment-platforms.md) - running Peek on cloud platforms safely; read when changing deployment guidance.
- [Reference](src/content/docs/reference.md) - flags, environment variables, runtime settings, CLI config and endpoints; read when adding or changing a setting or flag.
