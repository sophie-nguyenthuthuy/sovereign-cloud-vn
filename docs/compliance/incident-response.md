# Incident Response

## Severities

| Sev | Definition                                                                       | Target time-to-mitigate |
| --- | -------------------------------------------------------------------------------- | ----------------------- |
| S0  | Customer data exposed or destroyed; full region outage                           | ≤ 1h                    |
| S1  | Partial customer-facing outage; significant security event                       | ≤ 4h                    |
| S2  | Degraded service; localised security event                                       | ≤ 1 business day        |
| S3  | Internal-only impact                                                             | ≤ 5 business days       |

## Regulatory deadlines

| Trigger                                                                  | Notify                                          | Within  |
| ------------------------------------------------------------------------ | ----------------------------------------------- | ------- |
| Personal data breach (Decree 13/2023 Art. 23)                            | Cybersecurity Department (A05, MPS); affected subjects | 72h     |
| Cybersecurity incident on critical system (Law on Cybersecurity Art. 24) | A05 / VNCERT                                    | 24h     |
| Outage affecting telecom service                                         | Authority of Telecommunications (Cục Viễn thông)| 1h      |

## Process

1. **Declare** — On-call SRE pages the incident commander (IC). Slack channel
   `#incident-<id>` is auto-provisioned.
2. **Contain** — Apply pre-authorised playbooks from `docs/runbooks/`.
3. **Communicate** — Status page updates every 30 min for S0/S1.
4. **Notify regulators** — Legal owns the regulator-comms path; templates at
   `docs/compliance/templates/`.
5. **Resolve** — Service restored, customers notified.
6. **Post-mortem** — Blameless, within 5 business days. Filed in
   `docs/postmortems/` (template provided).

## Pre-authorised actions during S0

- Pull a region from the global load balancer.
- Rotate compromised credentials platform-wide.
- Quarantine a tenant suspected of being the breach vector.

All pre-authorised actions are post-hoc reviewed.
