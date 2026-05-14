# ADR-0002 — No cross-region replication by default

- **Status:** Accepted
- **Date:** 2026-02-14

## Context

Some customers may ask for HN ↔ HCM replication of customer data for DR.
However, Decree 53/2022 Art. 26.2 requires the data to stay *in Vietnam*, not
in a *specific region*. So cross-region replication is legally permissible —
but it complicates residency attestation, MPS access, and audit-log slicing.

## Decision

Cross-region replication is **off by default**. Tenants who require it must:

1. Sign an addendum acknowledging the implications.
2. Pay an explicit line item (egress + storage).
3. Accept that residency attestation is then issued per *country*, not per
   region.

## Consequences

- Default tenant attestation is per-region — strongest signal to customers.
- Customers retain the option to scale up DR posture for a fee.
- The egress firewall has a per-tenant allow-list (HN-HCM) that is *off* by
  default and requires dual approval to enable.
