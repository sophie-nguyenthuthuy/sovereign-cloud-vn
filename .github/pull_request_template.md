<!--
Thank you for contributing to Sovereign Cloud VN.
Commits touching docs/compliance, contracts/, services/compliance,
services/billing/internal/einvoice, or infrastructure/ must include a
'Compliance:' trailer referencing the relevant article.
-->

## What

<!-- Short description of the change. -->

## Why

<!-- Motivation; link issues. -->

## Compliance impact

- [ ] No compliance impact
- [ ] Data residency (Decree 53 Art. 26)
- [ ] Audit log integrity
- [ ] Personal data handling (Decree 13/2023)
- [ ] Billing / e-invoice (Circular 78/2021)

## Test plan

- [ ] `make fmt lint test`
- [ ] `helm lint infrastructure/helm/sovereign-cloud`
- [ ] Integration tests pass
