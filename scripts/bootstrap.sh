#!/usr/bin/env bash
# Bootstrap local dev toolchain. Idempotent.
set -euo pipefail

err() { echo "error: $*" >&2; exit 1; }
note() { echo "==> $*"; }

command -v go >/dev/null || err "Go 1.22+ required"
command -v node >/dev/null || err "Node 20+ required"
command -v docker >/dev/null || err "Docker required"

note "Installing Go toolchain pieces"
go install github.com/bufbuild/buf/cmd/buf@latest
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install github.com/jackc/tern/v2/cmd/tern@latest

note "Enabling Corepack (pnpm)"
corepack enable
corepack prepare pnpm@latest --activate

note "Installing portal deps"
(cd apps/portal && pnpm install)

note "Done"
