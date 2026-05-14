#!/usr/bin/env bash
# Aggregate security scanners. CI runs each individually too.
set -euo pipefail

note() { echo "==> $*"; }

note "trivy (filesystem)"
if command -v trivy >/dev/null; then
  trivy fs --scanners vuln,secret,misconfig --severity HIGH,CRITICAL .
else
  echo "(skip: trivy not installed)"
fi

note "gosec"
if command -v gosec >/dev/null; then
  gosec ./apps/... ./services/... ./packages/sdk-go/...
else
  echo "(skip: gosec not installed)"
fi

note "hadolint"
if command -v hadolint >/dev/null; then
  find . -name Dockerfile -print0 | xargs -0 -r hadolint
else
  echo "(skip: hadolint not installed)"
fi

note "Done"
