# ADR-0003 — VND as system currency of record

- **Status:** Accepted
- **Date:** 2026-02-14

## Context

State Bank of Vietnam regulations (Circular 32/2013/TT-NHNN, Ordinance on
Foreign Exchange) require domestic transactions between resident parties to
be priced and settled in VND. Our customers are predominantly Vietnamese
enterprises and foreign SaaS with VN-registered local entities — all
transacting in VND.

## Decision

- **System currency of record: `VND`.** All pricing, invoicing, accounting,
  and bookkeeping are in VND with zero decimal places.
- Money is stored as `int64` representing đồng (no minor unit).
- A separate `*_display_usd_estimate` field is shown in the portal for
  customer convenience using the daily mid-market rate; never used for billing.
- USD-denominated cost inputs (e.g. upstream cloud transit) are converted to
  VND at the **monthly closing rate** from Vietcombank wholesale rates, fixed
  on day 1 of the cycle.

## Consequences

- No floating-point in financial code paths.
- E-invoice (hoadondientu.gdt.gov.vn) integration is straightforward — VND is
  the only supported currency for domestic VAT invoices anyway.
- Foreign-currency hedging is an upstream-procurement concern, not a
  customer-facing one.

## Implementation pointers

- `services/billing/internal/vnd` — money type, rounding rules.
- `services/billing/internal/tax` — VAT 10% (standard) / 8% (relief windows) / 0%.
- `services/billing/internal/einvoice` — GDT integration.
