# ADR-0001 — Multi-region control plane

- **Status:** Accepted
- **Date:** 2026-02-14
- **Decision-makers:** Platform leads, SRE, Security

## Context

We operate two regions (`vn-hn-1`, `vn-hcm-1`) and plan a third (`vn-dn-1`).
Customers expect the control plane (signup, billing, K8s lifecycle) to remain
available even if a single region fails. However, *customer data* must remain
region-pinned per Decree 53/2022.

## Decision

The control plane runs as a single logical service replicated across all
regions via Raft (etcd) for *metadata only*. Customer-data plane stays
region-local.

```
                          control plane (logical)
              ┌────────────────────────────────────────────┐
              │  IAM, tenancy, billing config, K8s specs   │
              └────────────────┬───────────────────────────┘
                               │
                  Raft across regions (3 voters + 2 learners)
                               │
       ┌───────────────────────┼───────────────────────┐
       │                       │                       │
   vn-hn-1 (AZ-a leader)   vn-hcm-1 (AZ-a)          vn-dn-1 (witness)
```

## Consequences

- Control-plane writes carry an extra RTT between HN and HCM (~25 ms).
- Customer data is never on the Raft log; only metadata is replicated.
- Witness in vn-dn-1 protects against HN ↔ HCM split-brain.
- A region failure does not require failover for the control plane —
  surviving voters keep quorum.

## Alternatives considered

- **Single-region control plane (HN-only).** Rejected: HN outage takes down
  HCM customers' management surface, even though their data is fine.
- **Active/active per-region control planes.** Rejected: tenant uniqueness and
  global billing become eventually consistent — incompatible with VAT and
  e-invoice deterministic numbering (Circular 78/2021 §10).
