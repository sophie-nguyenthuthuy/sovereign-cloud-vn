# Go-Live Checklist

## Legal & corporate

- [ ] VN-registered legal entity (Doanh nghiệp) with valid ĐKKD.
- [ ] Tax code registered; VAT method declared (`khấu trừ` for our scale).
- [ ] E-invoice provider contract signed; GDT registration acknowledged.
- [ ] Sub-licence for cloud / hosting from MIC (if applicable).
- [ ] Insurance: cyber + general liability.
- [ ] DPO appointed and registered with MPS.

## Infrastructure

- [ ] HN colo: rack space, cross-connect, ≥ 2 power feeds, ≥ 2 transit providers.
- [ ] HCM colo: same.
- [ ] BGP ASN obtained from VNNIC; prefixes announced.
- [ ] Out-of-band management (separate ASN/path).
- [ ] DDoS scrubbing in place (BKAV / VNCERT partner).
- [ ] WORM bucket(s) provisioned and policies attested.

## Platform

- [ ] All `make test`, `make integration`, `make security-scan` green on `main`.
- [ ] Helm chart applied to prod cluster via ArgoCD app-of-apps.
- [ ] Daily residency attestation cron firing and storing to evidence bucket.
- [ ] Audit chain root published to status page each day.

## Customer-facing

- [ ] Pricing in VND published.
- [ ] MSA, DPA, SLA finalised (legal-signed) in Vietnamese.
- [ ] Portal i18n: vi (primary), en (fallback).
- [ ] Customer support hotline + 1800 number live.
- [ ] Self-service signup gated by KYB (business-registration certificate).

## Operations

- [ ] Runbook for each S0/S1 playbook exercised in a game day.
- [ ] On-call rotation in PagerDuty / OpsGenie; legal/comms rotation defined.
- [ ] Quarterly DR exercise scheduled.
