# Audit logging

## Topology

```
service ── OTLP/gRPC ──► audit-collector ──► PostgreSQL (append-only) ──┐
                                              │                          │
                                              └─► S3 (Object Lock) ──────┘
                                                       │
                                                       └─► daily rotation, 26-month retention
```

- 24 months mandated by Decree 53 Art. 26; we keep 26 to cover audit window.
- `audit-collector` is `services/compliance` running with a write-only role.
- PostgreSQL uses pg-cron + pg_partman to roll partitions monthly.
- S3 uses object-lock in **compliance mode** (cannot be deleted, even by root).

## Schema

The canonical record is defined in `packages/proto/v1/audit.proto`:

```protobuf
message AuditEvent {
  string id = 1;                       // ULID
  google.protobuf.Timestamp at = 2;
  string actor = 3;                    // sub claim
  string action = 4;                   // e.g. "k8s.cluster.create"
  string resource = 5;                 // urn:scvn:vn-hn-1:tenant:abc:cluster:xyz
  string region = 6;                   // vn-hn-1, ...
  Outcome outcome = 7;
  map<string,string> attributes = 8;
  bytes prev_hash = 9;                 // tamper-evident chain
  bytes signature = 10;                // ed25519
}
```

Each row is hashed; the next row carries `prev_hash` of the previous row. Daily
attestation publishes the chain root. Any tampering breaks the chain at the
next attestation cycle.

## Indexing for MPS access

Police requests under Law on Cybersecurity Art. 26.4 require lookup by:

- `actor` (user identifier in tenant scope),
- time range,
- `tenant`.

We maintain composite indices on `(tenant, actor, at)` and `(tenant, at)`.
Response time SLA for a lookup is **≤ 4 hours** from receipt of a validated
court order.
