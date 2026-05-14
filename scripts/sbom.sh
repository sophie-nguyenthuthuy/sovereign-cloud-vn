#!/usr/bin/env bash
# Generate SBOMs (SPDX JSON) for each container image. Requires syft.
set -euo pipefail

services=(api billing compliance k8s-broker baremetal contracts portal)
registry="${REGISTRY:-registry.vn-hn-1.scvn.local}"
tag="${TAG:-$(git rev-parse --short HEAD)}"

if ! command -v syft >/dev/null; then
  echo "syft not installed: https://github.com/anchore/syft" >&2
  exit 1
fi

mkdir -p dist/sbom
for s in "${services[@]}"; do
  echo "==> sbom: $s"
  syft "${registry}/${s}:${tag}" -o spdx-json > "dist/sbom/${s}.spdx.json"
done
echo "SBOMs in dist/sbom/"
