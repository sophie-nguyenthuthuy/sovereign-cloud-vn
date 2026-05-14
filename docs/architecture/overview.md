# Architecture overview

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                          Customer (browser / CLI / SDK)                      │
└─────────────────────────────┬────────────────────┬──────────────────────────┘
                              │                    │
                       portal (Next.js)     api (Go, gRPC+REST)
                              │                    │
                              └─────────┬──────────┘
                                        │
                ┌───────────────────────┼────────────────────────┐
                │                       │                        │
        services/billing         services/compliance      services/contracts
        (VND, VAT, e-invoice)    (audit, residency)       (MSA, DPA, SLA, e-sign)
                │                       │                        │
                └────┬──────────────────┼───────────┬────────────┘
                     │                  │           │
              ┌──────┴──────┐    ┌──────┴──────┐    │
              │ k8s-broker  │    │ baremetal   │    │
              │  (CAPI)     │    │ (Redfish)   │    │
              └──────┬──────┘    └──────┬──────┘    │
                     │                  │           │
        ┌────────────┴──────────────────┴───────────┴────────────┐
        │              Data plane (per-region)                    │
        │  ┌──────────────┐    ┌──────────────┐                   │
        │  │ vn-hn-1      │    │ vn-hcm-1     │                   │
        │  │ Cau Giay DC  │    │ Thu Duc DC   │                   │
        │  │ AZ-a / AZ-b  │    │ AZ-a / AZ-b  │                   │
        │  └──────────────┘    └──────────────┘                   │
        └─────────────────────────────────────────────────────────┘
```

## Trust boundaries

- **Customer ↔ Portal**: TLS 1.3 only; mTLS available for API.
- **Portal ↔ Control plane**: short-lived bearer (10 min), OIDC.
- **Control plane ↔ Services**: SPIFFE/SPIRE identities; mTLS through mesh.
- **Services ↔ Data plane**: tenant-scoped tokens.
- **Internal admin ↔ Control plane**: hardware-token-backed OIDC + JIT roles.

## Region topology

Each region has two availability zones (AZs) in distinct physical buildings
within the same metro:

| Region    | Metro | AZ-a power feed | AZ-b power feed | Inter-AZ latency |
| --------- | ----- | --------------- | --------------- | ---------------- |
| vn-hn-1   | HN    | EVN Tay Ho      | EVN Cau Giay    | ≤ 1.2 ms         |
| vn-hcm-1  | HCM   | EVN Thu Duc     | EVN Quan 1      | ≤ 1.5 ms         |

Inter-region (HN ↔ HCM) is **only** used for control-plane state replication
(metadata, IAM); customer data is *never* replicated cross-region by default.

## Failure domains

- **AZ failure**: control plane survives (3-node Raft across AZs and a witness);
  managed K8s clusters survive if multi-AZ was chosen at creation time.
- **Region failure**: another region remains operational. Customers may opt in
  to multi-region by deploying their own application-level replication.
- **Cross-region failure**: control plane goes read-only; data plane continues
  to serve.

## Records & data classes

| Class       | Examples                                              | Where stored                                  |
| ----------- | ----------------------------------------------------- | --------------------------------------------- |
| Identity    | tenant, user, role bindings                           | PostgreSQL (control plane, replicated 2 AZs)  |
| Billing     | invoices, line items                                  | PostgreSQL + WORM S3                          |
| Audit       | every mutation, every authz decision                  | PostgreSQL (append-only) + WORM S3 (24+ mo)   |
| Telemetry   | metrics, traces, logs                                 | Per-region Prometheus / Tempo / Loki          |
| Customer    | volumes, snapshots, secrets                           | Ceph / KMS (per-region)                       |

## See also

- [ADR-0001 — Multi-region control plane](../adr/0001-multi-region-control-plane.md)
- [ADR-0002 — Why no cross-region replication by default](../adr/0002-no-cross-region-replication.md)
- [ADR-0003 — VND as system currency of record](../adr/0003-vnd-system-currency.md)
