# Sovereign Cloud VN

Vietnam-resident managed cloud platform for **Decree 53/2022/ND-CP** compliance.

> Foreign SaaS providers and Vietnamese enterprises with end-users in Vietnam
> must store and process personal/system data inside the Socialist Republic of
> Vietnam. This platform delivers managed Kubernetes and bare-metal infrastructure
> in Hanoi (HN) and Ho Chi Minh City (HCM) data centers, with VND billing,
> Vietnamese-language contracts, and verifiable data-residency guarantees.

🇻🇳 [Tiếng Việt](README.vi.md)

---

## Why this exists

Decree 53/2022/ND-CP (effective 1 Oct 2022) — the implementing decree for
Vietnam's Law on Cybersecurity — requires:

1. **Domestic data storage** for personal data, system-generated data, and
   relationship data of users in Vietnam.
2. **A local branch or representative office** for foreign offering services
   in scope.
3. **Storage duration ≥ 24 months** for in-scope data; ≥ 24 months for log data.
4. **Right of MPS access** on lawful request within prescribed timeframes.

This platform is engineered specifically to meet those obligations end-to-end:
infrastructure → data-plane → contracts → invoicing.

## What we run

| Layer            | Technology                                                       |
| ---------------- | ---------------------------------------------------------------- |
| Control plane    | Go 1.22, gRPC + REST, PostgreSQL 16, NATS JetStream              |
| Customer portal  | Next.js 14 (App Router), TypeScript, Tailwind, i18n (vi/en)      |
| Managed K8s      | Cluster API + Kubeadm, Cilium CNI, OPA/Gatekeeper, Velero        |
| Bare-metal       | MAAS, Redfish/IPMI, Tinkerbell, sbctl secure-boot                |
| Observability    | OpenTelemetry, Prometheus, Loki, Grafana, Tempo                  |
| Billing          | VND (đồng), VAT 10%, integration with [hoadondientu.gdt.gov.vn](https://hoadondientu.gdt.gov.vn) |
| Compliance       | Immutable audit log (append-only PostgreSQL + WORM S3), residency policy engine |

## Regions

| Region    | Data center          | AZ count | Status                  |
| --------- | -------------------- | -------- | ----------------------- |
| `vn-hn-1` | Hanoi (Cau Giay)     | 2        | GA                      |
| `vn-hcm-1`| HCMC (Thu Duc / D1)  | 2        | GA                      |
| `vn-dn-1` | Da Nang              | 1        | Planned 2026-Q3         |

Cross-region replication is **disabled by default** to honour data-residency
guarantees; replication outside VN territory is structurally impossible
(network egress is policy-blocked at the gateway — see
[docs/compliance/data-residency.md](docs/compliance/data-residency.md)).

## Repository layout

```
.
├── apps/
│   ├── api/                 # Control-plane API (Go)
│   └── portal/              # Customer portal (Next.js)
├── services/
│   ├── billing/             # VND billing, VAT, e-invoice
│   ├── compliance/          # Audit log, residency enforcement
│   ├── k8s-broker/          # Managed Kubernetes provisioner
│   ├── baremetal/           # Bare-metal provisioner (Redfish/IPMI)
│   └── contracts/           # Vietnamese contract management
├── packages/
│   ├── proto/               # Protobuf / gRPC definitions
│   ├── sdk-go/              # Go SDK
│   └── sdk-ts/              # TypeScript SDK
├── infrastructure/
│   ├── terraform/           # IaC for DC-HN and DC-HCM
│   ├── kubernetes/          # Kustomize overlays per region
│   ├── helm/                # Helm chart for the platform
│   ├── ansible/             # Bare-metal config management
│   └── packer/              # Base image builds
├── contracts/               # Vietnamese-law master agreements
├── docs/
│   ├── compliance/          # Decree 53 mapping, DPIAs, runbooks
│   ├── architecture/        # ADRs, diagrams
│   └── runbooks/            # SRE on-call docs
├── deploy/                  # Compose + ArgoCD app-of-apps
└── test/                    # Integration + e2e tests
```

## Getting started (local dev)

```bash
# Prereqs: Go 1.22, Node 20, Docker, Make
make bootstrap          # tools: buf, sqlc, golangci-lint, pnpm
make proto              # generate gRPC stubs
make migrate            # apply DB migrations to local Postgres
make dev                # start full stack via docker compose
```

Open <http://localhost:3000> for the customer portal.

## Production deployment

```bash
# 1. Provision DC-HN
cd infrastructure/terraform/envs/dc-hn
terraform init && terraform apply

# 2. Bootstrap the management cluster + Helm
make deploy ENV=dc-hn
```

See [docs/architecture/overview.md](docs/architecture/overview.md) for the full
runbook.

## Compliance posture

| Control                                  | Implementation                                                              |
| ---------------------------------------- | --------------------------------------------------------------------------- |
| Decree 53 Art. 26 — domestic storage     | All persistent volumes are pinned to VN regions; egress firewall enforced.  |
| Decree 53 Art. 26 — 24-month retention   | WORM S3 + Postgres logical replication to cold archive.                     |
| Law on Cybersecurity Art. 26 — MPS access| Tenanted [legal-hold workflow](docs/compliance/mps-access.md).               |
| Decree 13/2023 — personal data           | DPIA template + processor agreements in [contracts/](contracts/).            |
| Circular 67/2023/TT-BTC — e-invoice      | [services/billing/internal/einvoice](services/billing/internal/einvoice).   |

## License

Source code: Apache-2.0. Contract templates: CC-BY-4.0. See [LICENSE](LICENSE).

## Status

This repository is the platform engineering scaffold. It is production-shaped
but not production-deployed — see [docs/runbooks/go-live-checklist.md](docs/runbooks/go-live-checklist.md).
