# Contributing

## Workflow

1. Open an issue describing the change before opening a PR for non-trivial work.
2. Branch from `main` using a descriptive prefix: `feat/`, `fix/`, `chore/`, `docs/`, `sec/`.
3. Run `make fmt lint test` locally.
4. Open PR; CI must be green and CODEOWNERS approvals must be in place.

## Commit messages

We follow [Conventional Commits](https://www.conventionalcommits.org/).
Compliance-touching commits **must** include a `Compliance:` trailer referencing
the relevant article, e.g.:

```
feat(residency): block egress to non-VN ASNs

Implements policy enforcement at the cluster-egress firewall.

Compliance: Decree 53/2022 Art. 26.3
```

## Code style

- Go: enforced via `golangci-lint` (see `.golangci.yml`).
- TS: ESLint + Prettier; pnpm-managed.
- Migrations: forward-only; never edit a merged migration.
