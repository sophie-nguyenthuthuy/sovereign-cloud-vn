# Data Residency Enforcement

> Owner: @scvn/security. Last reviewed: 2026-05-01.

## Guarantee

For every tenant placed in a `vn-*` region, **all** of the following are pinned
to that region:

- Customer compute (K8s nodes, bare-metal hosts)
- Customer-mounted persistent volumes (Ceph RBD, NFS, S3)
- Database primaries and replicas
- Backup snapshots (object lock, cross-region copy disabled)
- Audit logs (`services/compliance` WORM bucket)
- Telemetry traces, metrics, logs (`infrastructure/kubernetes/base/observability`)

Egress from any of the above to a non-VN ASN is **policy-blocked** at the
border firewall and at the L7 service mesh egress gateway.

## Enforcement layers (defence in depth)

| Layer       | Mechanism                                                                                                                                                | Failure mode                                              |
| ----------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------- |
| Hardware    | Physical inventory at HN and HCM colos only; serials tracked in Ansible inventory.                                                                       | Inventory drift alarmed via prometheus rule `inventory-drift`. |
| Network     | BGP communities restrict prefix announcements to VN ASNs (VNNIC). Egress firewall has explicit allow-list keyed by GeoIP MMDB (refreshed weekly).         | Default deny; alarmed via `egress-deny-spike`.            |
| Cluster     | Kubernetes admission controller (`services/compliance/internal/residency`) rejects pods/PVCs without `scvn.io/region` label matching the cluster region. | Admission denial -> audit event `residency.admission.deny`.|
| Application | Each control-plane mutation carries a `region` claim in its JWT; mismatched claims yield HTTP 451 (Unavailable for Legal Reasons).                       | Audited via `audit.api.v1`.                               |
| Data        | S3 bucket policies forbid `s3:ReplicateObject` cross-region; object-lock + WORM enforced.                                                                | IAM evaluation logs.                                      |

## Daily attestation

The compliance service publishes a signed JSON attestation to the
`evidence/` bucket each 00:30 ICT:

```json
{
  "as_of": "2026-05-14T17:30:00Z",
  "region": "vn-hn-1",
  "pv_count": 4218,
  "pv_outside_region": 0,
  "egress_deny_24h": 1287,
  "signed_by": "scvn-compliance@vn-hn-1",
  "signature": "ed25519:..."
}
```

## Customer right-to-verify

Customers can pull the attestation via:

```
GET /v1/regions/{region}/attestations?date=YYYY-MM-DD
Authorization: Bearer <tenant-token>
```

Returns the signed JSON and the ed25519 public key, so the customer can verify
the signature offline.
